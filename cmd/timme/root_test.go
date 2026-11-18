package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

func TestRootCommands(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		name     string
		args     []string
		contains string
		usage    bool
	}{
		{"help", []string{"--help"}, "serve", false},
		{"version", []string{"version"}, version, false},
		{"bad flag", []string{"serve", "--unknown"}, "", true},
		{"unknown command", []string{"unknown"}, "", true},
		{"bad arguments", []string{"serve", "unexpected"}, "", true},
		{"bad address", []string{"serve", "--address", "invalid"}, "", true},
		{"bad timezone", []string{"serve", "--timezone", "invalid/zone"}, "", true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newRoot()
			var output bytes.Buffer
			cmd.SetOut(&output)
			cmd.SetErr(&output)
			cmd.SetArgs(tt.args)
			err := cmd.ExecuteContext(t.Context())
			var usage *usageError
			if tt.usage {
				if !errors.As(err, &usage) {
					t.Fatalf("expected usage error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(output.String(), tt.contains) {
				t.Fatalf("output: %s", output.String())
			}
		})
	}
}

func TestConfigurationPrecedence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "timme.yaml")
	if err := os.WriteFile(path, []byte("address: 127.0.0.1:2000\nhost-key: file-key\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("TIMME_ADDRESS", "127.0.0.1:3000")
	t.Setenv("TIMME_HOST_KEY", "env-key")
	for _, tt := range []struct {
		name     string
		flags    []string
		expected string
	}{
		{"environment beats file", nil, "127.0.0.1:3000"},
		{"flag beats environment", []string{"--address", "127.0.0.1:4000"}, "127.0.0.1:4000"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			v := viper.New()
			cmd := newRootWithViper(v)
			serve, _, err := cmd.Find([]string{"serve"})
			if err != nil {
				t.Fatal(err)
			}
			// Replace server startup while retaining the actual configuration hook.
			serve.RunE = func(_ *cobra.Command, _ []string) error {
				if got := v.GetString("address"); got != tt.expected {
					t.Errorf("address = %q", got)
				}
				if got := v.GetString("host-key"); got != "env-key" {
					t.Errorf("host-key = %q", got)
				}
				return nil
			}
			cmd.SetArgs(append([]string{"serve", "--config", path}, tt.flags...))
			if err := cmd.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}
		})
	}
}
