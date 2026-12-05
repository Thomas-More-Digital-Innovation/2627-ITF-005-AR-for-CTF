// Command api serves booth data and checks answers for the AR CTF app.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/api"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/config"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/migrations"
	"github.com/Thomas-More-Digital-Innovation/2627-ITF-005-AR-for-CTF/code/api/internal/store"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 10 * time.Second
	writeTimeout      = 10 * time.Second
	idleTimeout       = 60 * time.Second

	answerLimit  = 3
	answerWindow = time.Minute
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	handler, closePool, err := newHandler(context.Background(), cfg)
	if err != nil {
		return err
	}
	defer closePool()
	srv := &http.Server{
		Addr: cfg.Addr, Handler: handler,
		ReadHeaderTimeout: readHeaderTimeout, ReadTimeout: readTimeout,
		WriteTimeout: writeTimeout, IdleTimeout: idleTimeout,
	}
	return fmt.Errorf("serve API: %w", srv.ListenAndServe())
}

// newHandler runs migrations, opens the booth pool and builds the router.
// The returned func closes the pool.
func newHandler(ctx context.Context, cfg config.Config) (http.Handler, func(), error) {
	conn, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("open migration database: %w", err)
	}
	if err := migrations.Up(ctx, conn); err != nil {
		_ = conn.Close()
		return nil, nil, err
	}
	if err := conn.Close(); err != nil {
		return nil, nil, fmt.Errorf("close migration database: %w", err)
	}
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, fmt.Errorf("open booth database: %w", err)
	}
	limiter := api.NewWindowLimiter(answerLimit, answerWindow, time.Now)
	return api.NewRouter(store.New(pool), cfg.AdminSecret, cfg.StaffOverrideCode, limiter), pool.Close, nil
}
