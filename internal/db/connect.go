package db

import (
	"context"
	"database/sql"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

var lock = &sync.Mutex{}
var instance *sql.DB

func Get() (*sql.DB, error) {
	var err error
	if instance == nil {
		lock.Lock()
		defer lock.Unlock()
		instance, err = connect()
	}

	return instance, err
}

func connect() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "app.db")

	if err != nil {
		return nil, err
	}
	// SQLite: serialize connections to avoid "database is locked" surprises.
	db.SetMaxOpenConns(1)
	db.SetConnMaxIdleTime(5 * time.Minute)

	// Pragmas that improve durability & concurrency for most apps.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// WAL allows readers while a writer is active.
	if _, err := db.ExecContext(ctx, `PRAGMA journal_mode=WAL;`); err != nil {
		_ = db.Close()
		return nil, err
	}
	// Reasonable sync + busy timeout so we patiently wait on short locks.
	db.ExecContext(ctx, `PRAGMA synchronous=NORMAL;`)
	db.ExecContext(ctx, `PRAGMA busy_timeout=5000;`) // 5s

	// Optional: enforce foreign keys.
	db.ExecContext(ctx, `PRAGMA foreign_keys=ON;`)

	return db, nil
}
