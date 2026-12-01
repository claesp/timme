package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/anmitsu/go-shlex"
	"github.com/charmbracelet/ssh"
	"github.com/charmbracelet/wish"

	"timme/internal/app"
	"timme/internal/exporter"
)

func isExportRequest(session ssh.Session) bool {
	if len(session.RawCommand()) > 4096 {
		return false
	}
	fields := strings.Fields(session.RawCommand())
	return len(fields) > 0 && fields[0] == "export"
}

func exportMiddleware(repo app.Repository, logger *slog.Logger) wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(session ssh.Session) {
			if session.RawCommand() == "" {
				next(session)
				return
			}
			ctx, cancel := context.WithTimeout(session.Context(), 30*time.Second)
			defer cancel()
			args, err := shlex.Split(session.RawCommand(), true)
			code, message := 0, ""
			if err != nil {
				code, message = 2, "invalid command quoting"
			} else {
				command := exporter.NewCommand(app.New(repo, session.User()))
				command.SetArgs(args[1:])
				command.SetOut(exportWriter{ctx: ctx, output: session})
				command.SetErr(session.Stderr())
				if err := command.ExecuteContext(ctx); err != nil {
					code, message = 2, err.Error()
					var operation *exporter.OperationError
					if errors.As(err, &operation) {
						logger.Error("export failed", "user", session.User(), "error", err)
						code, message = 1, "export failed. Try again or contact the server administrator"
					}
				}
			}
			if message != "" {
				if _, err := fmt.Fprintln(session.Stderr(), "Error:", message); err != nil {
					logger.Debug("export error output failed", "error", err)
				}
			}
			if err := session.Exit(code); err != nil {
				logger.Debug("export session closed", "error", err)
			}
		}
	}
}

type exportWriter struct {
	ctx    context.Context
	output io.Writer
}

func (w exportWriter) Write(data []byte) (int, error) {
	if err := w.ctx.Err(); err != nil {
		return 0, err
	}
	return w.output.Write(data)
}
