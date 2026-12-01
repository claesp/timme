// Package exporter writes authenticated entry exports without terminal formatting.
package exporter

import (
	"context"
	"errors"
	"strings"

	"github.com/spf13/cobra"

	"timme/internal/app"
	"timme/internal/domain"
)

type EntrySource interface {
	Export(context.Context, app.ExportOptions) (domain.Export, error)
}

// OperationError distinguishes failures from invalid command arguments.
type OperationError struct{ Err error }

func (e *OperationError) Error() string { return e.Err.Error() }
func (e *OperationError) Unwrap() error { return e.Err }

// NewCommand creates the command allowed through authenticated SSH exec sessions.
func NewCommand(source EntrySource) *cobra.Command {
	root := &cobra.Command{
		Use: "export", Short: "Export your time entries",
		SilenceUsage: true, SilenceErrors: true,
		Args:              cobra.NoArgs,
		RunE:              func(*cobra.Command, []string) error { return domain.Invalid("use export entries with --period") },
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	var options app.ExportOptions
	var format string
	entries := &cobra.Command{
		Use: "entries", Short: "Export entries for a year, month, or day",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if options.Period == "" {
				return domain.Invalid("period is required")
			}
			if format != "csv" && format != "text" {
				return domain.Invalid("format must be csv or text")
			}
			for _, name := range []string{"project", "customer"} {
				flag := cmd.Flags().Lookup(name)
				if flag.Changed && strings.TrimSpace(flag.Value.String()) == "" {
					return domain.Invalid(name + " must be a name or ID")
				}
			}
			data, err := source.Export(cmd.Context(), options)
			if err != nil {
				var invalid *domain.ValidationError
				if errors.As(err, &invalid) {
					return err
				}
				return &OperationError{Err: err}
			}
			switch format {
			case "csv":
				err = WriteCSV(cmd.OutOrStdout(), data)
			case "text":
				err = WriteText(cmd.OutOrStdout(), data)
			}
			if err != nil {
				return &OperationError{Err: err}
			}
			return nil
		},
	}
	entries.Flags().StringVar(&options.Period, "period", "", "Year, month, or day: YYYY, YYYY-MM, YYYY-MM-DD")
	entries.Flags().StringVar(&format, "format", "csv", "Output format: csv or text")
	entries.Flags().StringVar(&options.Project, "project", "", "Project name or ID")
	entries.Flags().StringVar(&options.Customer, "customer", "", "Customer name or ID")
	entries.MarkFlagsMutuallyExclusive("project", "customer")
	root.AddCommand(entries)
	return root
}
