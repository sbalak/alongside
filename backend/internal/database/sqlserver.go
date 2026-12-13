// Package database opens the SQL Server connection pool.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"

	_ "github.com/microsoft/go-mssqldb"
	_ "github.com/microsoft/go-mssqldb/namedpipe"
)

// Open connects with Windows authentication for LocalDB, or SQL authentication
// when the configuration says so. The pool is pinged before it is returned.
func Open(ctx context.Context, cfg config.Config) (*sql.DB, error) {
	server := cfg.SQLServerHost
	protocol := ""
	serverSPN := ""
	if instance, ok := config.LocalDBInstance(cfg.SQLServerHost); ok {
		pipe, err := localDBPipe(ctx, instance)
		if err != nil {
			return nil, err
		}
		server = strings.TrimPrefix(pipe, "np:")
		protocol = "np"
		// The pipe path is not a valid SSPI target. Use the machine name instead.
		host, err := os.Hostname()
		if err != nil || host == "" {
			return nil, fmt.Errorf("local machine name: %w", err)
		}
		serverSPN = "MSSQLSvc/" + host
	}

	dsn, err := cfg.SQLServerDSN(server, protocol, serverSPN)
	if err != nil {
		return nil, err
	}

	db, err := sql.Open("sqlserver", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sql server: %w", err)
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sql server: %w", err)
	}
	return db, nil
}
