package database

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/sbalak/alongside/backend/internal/config"
)

func TestLocalPoolReopensWhenTheConnectionIsDead(t *testing.T) {
	dead := deadPool(t)
	opened := 0
	pool := &Pool{
		db:    dead,
		local: true,
		cfg:   config.Config{},
		openDB: func(context.Context, config.Config) (*sql.DB, error) {
			opened++
			return nil, errors.New("still unavailable")
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := pool.PingContext(ctx)
	if err == nil {
		t.Fatal("expected the replacement to fail")
	}
	if opened != 1 {
		t.Fatalf("replacement attempts = %d", opened)
	}
}

func TestHostedPoolDoesNotReplaceTheConnection(t *testing.T) {
	dead := deadPool(t)
	opened := 0
	pool := &Pool{
		db:    dead,
		local: false,
		openDB: func(context.Context, config.Config) (*sql.DB, error) {
			opened++
			return nil, errors.New("unused")
		},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := pool.BeginTx(ctx, nil)
	if err == nil {
		t.Fatal("expected the dead connection to fail")
	}
	if opened != 0 {
		t.Fatalf("replacement attempts = %d", opened)
	}
}

func deadPool(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlserver", "server=127.0.0.1;port=1;connection timeout=1;database=none;encrypt=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}
