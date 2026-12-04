// Command pathwise serves the learning-path service: a web UI and a JSON API
// that turn a skill profile and a goal into a path to work through.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gcannelloni/pathwise"
	"github.com/gcannelloni/pathwise/internal/advisor"
	"github.com/gcannelloni/pathwise/internal/llm"
	"github.com/gcannelloni/pathwise/internal/service"
	"github.com/gcannelloni/pathwise/internal/skill"
	"github.com/gcannelloni/pathwise/internal/store"
	"github.com/gcannelloni/pathwise/internal/web"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("pathwise stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	addr := flag.String("addr", "127.0.0.1:8080", "address to listen on")
	dbPath := flag.String("db", "pathwise.db", "path of the SQLite database file")
	backend := flag.String("llm", "claude", "LLM behind the advisor: "+strings.Join(llm.Backends, ", "))
	model := flag.String("llm-model", "", "model for the LLM backend (default: the backend's own)")
	timeout := flag.Duration("llm-timeout", 60*time.Second, "how long the advisor may wait for the LLM")
	flag.Parse()

	adv, err := newAdvisor(*backend, *model, *timeout, log)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, *dbPath)
	if err != nil {
		return err
	}
	defer st.Close()

	starter, err := skill.Decode(bytes.NewReader(pathwise.SkillsJSON))
	if err != nil {
		return err
	}
	if _, err := skill.NewGraph(starter); err != nil {
		return fmt.Errorf("starter skill graph: %w", err)
	}
	if err := st.SeedSkills(ctx, starter); err != nil {
		return err
	}

	srv, err := web.New(service.New(st, adv), log)
	if err != nil {
		return err
	}
	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- httpServer.ListenAndServe() }()
	log.Info("listening", "url", "http://"+*addr, "db", *dbPath, "llm", *backend)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// newAdvisor builds the advisor: an LLM that falls back to the skill graph,
// or the skill graph alone when the backend is "none".
func newAdvisor(backend, model string, timeout time.Duration, log *slog.Logger) (advisor.Advisor, error) {
	client, err := llm.New(backend, model)
	if err != nil {
		return nil, err
	}
	if client == nil {
		return advisor.Graph{}, nil
	}
	return advisor.Fallback{
		Primary:   advisor.NewLLM(client, timeout),
		Secondary: advisor.Graph{},
		Log:       log,
	}, nil
}
