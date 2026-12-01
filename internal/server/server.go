// Package server serves the terminal application over authenticated SSH sessions.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
	_ "time/tzdata"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"
	wishtea "github.com/charmbracelet/wish/bubbletea"
	"github.com/muesli/termenv"
	gossh "golang.org/x/crypto/ssh"

	"timme/internal/app"
	"timme/internal/auth"
	"timme/internal/tui"
)

type Config struct {
	Address        string
	HostKey        string
	AuthorizedKeys string
	Timezone       string
}

// New requires approved public keys and returns a cleanup function for the authorizer.
func New(cfg Config, repo app.Repository, logger *slog.Logger) (*ssh.Server, func() error, error) {
	location, err := time.LoadLocation(cfg.Timezone)
	if err != nil {
		return nil, nil, fmt.Errorf("load timezone: %w", err)
	}
	authorizer, err := auth.New(cfg.AuthorizedKeys)
	if err != nil {
		return nil, nil, err
	}
	fail := func(err error) (*ssh.Server, func() error, error) {
		return nil, nil, errors.Join(err, authorizer.Close())
	}
	if err := os.MkdirAll(filepath.Dir(cfg.HostKey), 0700); err != nil {
		return fail(fmt.Errorf("create host key directory: %w", err))
	}
	srv, err := wish.NewServer(
		wish.WithAddress(cfg.Address),
		wish.WithHostKeyPath(cfg.HostKey),
		wish.WithVersion("Timme"),
		wish.WithPublicKeyAuth(func(ctx ssh.Context, key ssh.PublicKey) bool { return authorizer.Allowed(ctx.User(), key) }),
		wish.WithIdleTimeout(30*time.Minute),
		wish.WithMaxTimeout(12*time.Hour),
		wish.WithMiddleware(wishtea.Middleware(func(session ssh.Session) (tea.Model, []tea.ProgramOption) {
			logger.Info("session opened", "user", session.User())
			pty, _, _ := session.Pty()
			model := tui.New(session.Context(), app.New(repo, session.User()), session.User(), time.Now().In(location), renderer(session, pty.Term), logger)
			var initial tea.Model = model
			if pty.Window.Width > 0 && pty.Window.Height > 0 {
				initial, _ = model.Update(tea.WindowSizeMsg{Width: pty.Window.Width, Height: pty.Window.Height})
			}
			return initial, []tea.ProgramOption{tea.WithAltScreen(), tea.WithContext(session.Context()), tea.WithEnvironment(append(session.Environ(), "TERM="+pty.Term))}
		}), exportMiddleware(repo, logger)),
	)
	if err != nil {
		return fail(fmt.Errorf("create ssh server: %w", err))
	}
	srv.ServerConfigCallback = func(ssh.Context) *gossh.ServerConfig { return &gossh.ServerConfig{MaxAuthTries: 3} }
	srv.SessionRequestCallback = func(session ssh.Session, requestType string) bool {
		_, _, hasTerminal := session.Pty()
		return (requestType == "shell" && hasTerminal) ||
			(requestType == "exec" && !hasTerminal && isExportRequest(session))
	}
	// Exports use SSH exec without a terminal. Forwarding and subsystems stay disabled.
	srv.ChannelHandlers = map[string]ssh.ChannelHandler{"session": ssh.DefaultSessionHandler}
	srv.RequestHandlers = map[string]ssh.RequestHandler{}
	srv.SubsystemHandlers = map[string]ssh.SubsystemHandler{}
	return srv, authorizer.Close, nil
}

func renderer(session ssh.Session, terminal string) *lipgloss.Renderer {
	// Terminal color queries can block forever on SSH streams whose clients do
	// not answer. Select colors from the declared terminal instead.
	profile := termenv.Ascii
	if terminal != "" && terminal != "dumb" {
		profile = termenv.ANSI
		if strings.Contains(terminal, "256color") {
			profile = termenv.ANSI256
		}
		for _, value := range session.Environ() {
			if value == "COLORTERM=truecolor" || value == "COLORTERM=24bit" {
				profile = termenv.TrueColor
			}
		}
	}
	r := lipgloss.NewRenderer(session, termenv.WithProfile(profile))
	// Lip Gloss otherwise inspects the server environment instead of using the
	// profile selected for this SSH client's terminal.
	r.SetColorProfile(profile)
	r.SetHasDarkBackground(true)
	return r
}

// Run serves SSH until cancellation, then allows five seconds before closing active connections.
func Run(ctx context.Context, srv *ssh.Server, logger *slog.Logger) error {
	if ctx.Err() != nil {
		return nil
	}
	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	logger.Info("server listening", "address", listener.Addr().String())
	result := make(chan error, 1)
	go func() { result <- srv.Serve(listener) }()
	select {
	case err := <-result:
		if errors.Is(err, ssh.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve ssh: %w", err)
	case <-ctx.Done():
		logger.Info("server stopping")
		// Serve can still be starting. Close the listener directly so shutdown
		// cannot miss it before the SSH library registers it.
		listenerErr := listener.Close()
		if errors.Is(listenerErr, net.ErrClosed) {
			listenerErr = nil
		}
		shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		shutdownErr := srv.Shutdown(shutdownCtx)
		if errors.Is(shutdownErr, net.ErrClosed) {
			shutdownErr = nil
		}
		if errors.Is(shutdownErr, context.DeadlineExceeded) {
			shutdownErr = srv.Close()
		}
		serveErr := <-result
		if errors.Is(serveErr, ssh.ErrServerClosed) || errors.Is(serveErr, net.ErrClosed) {
			serveErr = nil
		}
		return errors.Join(listenerErr, shutdownErr, serveErr)
	}
}
