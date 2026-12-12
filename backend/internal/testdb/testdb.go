// Package testdb is a scriptable database/sql driver for tests: one handler
// answers every query, so tests don't depend on query order.
package testdb

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
)

// Result is what a Handler returns for a query.
type Result struct {
	Columns []string
	Rows    [][]driver.Value
	// RowsAffected is used for Exec calls.
	RowsAffected int64
}

// Handler answers a single statement. Return ErrUnmocked (or any error) to make
// the statement fail.
type Handler func(query string, args []driver.Value) (Result, error)

// ErrUnmocked is the conventional error for statements a test did not script.
var ErrUnmocked = errors.New("testdb: unmocked statement")

var (
	registerOnce sync.Once
	handlers     sync.Map // dsn -> Handler
	counter      atomic.Int64
)

// Open returns a *sql.DB whose statements are answered by h.
func Open(h Handler) *sql.DB {
	registerOnce.Do(func() { sql.Register("testdb", drv{}) })
	dsn := fmt.Sprintf("db-%d", counter.Add(1))
	handlers.Store(dsn, h)
	db, err := sql.Open("testdb", dsn)
	if err != nil {
		panic(err)
	}
	return db
}

type drv struct{}

func (drv) Open(dsn string) (driver.Conn, error) {
	h, ok := handlers.Load(dsn)
	if !ok {
		return nil, fmt.Errorf("testdb: unknown dsn %q", dsn)
	}
	return &conn{h: h.(Handler)}, nil
}

type conn struct{ h Handler }

func (c *conn) Prepare(query string) (driver.Stmt, error) { return &stmt{c: c, q: query}, nil }
func (c *conn) Close() error                              { return nil }
func (c *conn) Begin() (driver.Tx, error)                 { return tx{}, nil }

func (c *conn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	res, err := c.h(query, values(args))
	if err != nil {
		return nil, err
	}
	return &rows{cols: res.Columns, data: res.Rows}, nil
}

func (c *conn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	res, err := c.h(query, values(args))
	if err != nil {
		return nil, err
	}
	return driver.RowsAffected(res.RowsAffected), nil
}

type tx struct{}

func (tx) Commit() error   { return nil }
func (tx) Rollback() error { return nil }

type stmt struct {
	c *conn
	q string
}

func (s *stmt) Close() error  { return nil }
func (s *stmt) NumInput() int { return -1 }
func (s *stmt) Exec(args []driver.Value) (driver.Result, error) {
	res, err := s.c.h(s.q, args)
	if err != nil {
		return nil, err
	}
	return driver.RowsAffected(res.RowsAffected), nil
}
func (s *stmt) Query(args []driver.Value) (driver.Rows, error) {
	res, err := s.c.h(s.q, args)
	if err != nil {
		return nil, err
	}
	return &rows{cols: res.Columns, data: res.Rows}, nil
}

type rows struct {
	cols []string
	data [][]driver.Value
	i    int
}

func (r *rows) Columns() []string { return r.cols }
func (r *rows) Close() error      { return nil }
func (r *rows) Next(dest []driver.Value) error {
	if r.i >= len(r.data) {
		return io.EOF
	}
	copy(dest, r.data[r.i])
	r.i++
	return nil
}

func values(named []driver.NamedValue) []driver.Value {
	out := make([]driver.Value, len(named))
	for i, n := range named {
		out[i] = n.Value
	}
	return out
}
