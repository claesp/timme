package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"timme/internal/server"
	"timme/internal/sqlite"
)

func newServe(v *viper.Viper) *cobra.Command {
	cmd := &cobra.Command{Use: "serve", Short: "Start the SSH server", Args: noArgs}
	cmd.Flags().String("address", "127.0.0.1:23234", "SSH listen address")
	cmd.Flags().String("database", "data/timme.db", "SQLite database file")
	cmd.Flags().String("host-key", "data/ssh_host_ed25519_key", "Persistent SSH host key file")
	cmd.Flags().String("authorized-keys", "data/authorized_keys", "Directory of public key files named after users")
	cmd.Flags().String("timezone", "UTC", "Timezone for the initial calendar date")
	cmd.RunE = func(cmd *cobra.Command, _ []string) (resultErr error) {
		cfg := server.Config{Address: v.GetString("address"), HostKey: v.GetString("host-key"), AuthorizedKeys: v.GetString("authorized-keys"), Timezone: v.GetString("timezone")}
		if err := validateServe(cfg, v.GetString("database")); err != nil {
			return &usageError{err}
		}
		logger := slog.New(slog.NewTextHandler(cmd.ErrOrStderr(), nil))
		store, err := sqlite.Open(cmd.Context(), v.GetString("database"))
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, store.Close()) }()
		srv, closeAuth, err := server.New(cfg, store, logger)
		if err != nil {
			return err
		}
		defer func() { resultErr = errors.Join(resultErr, closeAuth()) }()
		return server.Run(cmd.Context(), srv, logger)
	}
	return cmd
}

func validateServe(cfg server.Config, database string) error {
	_, port, err := net.SplitHostPort(cfg.Address)
	if err != nil {
		return fmt.Errorf("address must use host:port: %w", err)
	}
	n, err := strconv.Atoi(port)
	if err != nil || n < 1 || n > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	if database == "" || cfg.HostKey == "" || cfg.AuthorizedKeys == "" {
		return fmt.Errorf("database, host key, and authorized keys paths are required")
	}
	if _, err := time.LoadLocation(cfg.Timezone); err != nil {
		return fmt.Errorf("invalid timezone: %w", err)
	}
	return nil
}
