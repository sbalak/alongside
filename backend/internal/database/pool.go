package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"sync"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
)

// Pool is the SQL connection used by the API.
// LocalDB shuts down when nothing is connected, and the pipe name changes
// the next time it starts. A pool opened against the old pipe then fails
// every request until the process restarts. For LocalDB, a failed ping
// opens a new pool against the current pipe before the request continues.
type Pool struct {
	mu     sync.Mutex
	db     *sql.DB
	cfg    config.Config
	local  bool
	openDB func(context.Context, config.Config) (*sql.DB, error)
}

// NewPool opens SQL Server. The returned pool reconnects LocalDB after the
// instance has stopped.
func NewPool(ctx context.Context, cfg config.Config) (*Pool, error) {
	db, err := Open(ctx, cfg)
	if err != nil {
		return nil, err
	}
	_, local := config.LocalDBInstance(cfg.SQLServerHost)
	return &Pool{db: db, cfg: cfg, local: local, openDB: Open}, nil
}

// Close closes the current pool.
func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.db == nil {
		return nil
	}
	err := p.db.Close()
	p.db = nil
	return err
}

// PingContext checks the database, replacing a dead LocalDB pipe first.
func (p *Pool) PingContext(ctx context.Context) error {
	db, err := p.ready(ctx)
	if err != nil {
		return err
	}
	if p.local {
		return nil
	}
	return db.PingContext(ctx)
}

// BeginTx starts a transaction on a live connection.
func (p *Pool) BeginTx(ctx context.Context, opts *sql.TxOptions) (*sql.Tx, error) {
	db, err := p.ready(ctx)
	if err != nil {
		return nil, err
	}
	return db.BeginTx(ctx, opts)
}

// ExecContext runs a statement on a live connection.
func (p *Pool) ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error) {
	db, err := p.ready(ctx)
	if err != nil {
		return nil, err
	}
	return db.ExecContext(ctx, query, args...)
}

// QueryContext runs a query on a live connection.
func (p *Pool) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	db, err := p.ready(ctx)
	if err != nil {
		return nil, err
	}
	return db.QueryContext(ctx, query, args...)
}

// Conn returns a dedicated connection. The caller must close it.
// A session lock has to stay on this connection until it is released.
func (p *Pool) Conn(ctx context.Context) (*sql.Conn, error) {
	db, err := p.ready(ctx)
	if err != nil {
		return nil, err
	}
	return db.Conn(ctx)
}

// QueryRowContext runs a single-row query on a live connection.
func (p *Pool) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	db, err := p.ready(ctx)
	if err != nil {
		return rowError(err)
	}
	return db.QueryRowContext(ctx, query, args...)
}

func (p *Pool) ready(ctx context.Context) (*sql.DB, error) {
	p.mu.Lock()
	db := p.db
	local := p.local
	p.mu.Unlock()
	if db == nil {
		return nil, sql.ErrConnDone
	}
	if !local {
		return db, nil
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	err := db.PingContext(pingCtx)
	cancel()
	if err == nil {
		return db, nil
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return p.replace(ctx)
}

func (p *Pool) replace(ctx context.Context) (*sql.DB, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.db != nil {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := p.db.PingContext(pingCtx)
		cancel()
		if err == nil {
			return p.db, nil
		}
	}
	open := p.openDB
	if open == nil {
		open = Open
	}
	next, err := open(ctx, p.cfg)
	if err != nil {
		return nil, err
	}
	old := p.db
	p.db = next
	if old != nil {
		_ = old.Close()
	}
	return next, nil
}

// rowError returns a row whose Scan reports err.
func rowError(err error) *sql.Row {
	return sql.OpenDB(failConnector{err: err}).QueryRowContext(context.Background(), "")
}

type failConnector struct {
	err error
}

func (f failConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, f.err
}

func (f failConnector) Driver() driver.Driver {
	return failDriver{}
}

type failDriver struct{}

func (failDriver) Open(string) (driver.Conn, error) {
	return nil, driver.ErrBadConn
}
