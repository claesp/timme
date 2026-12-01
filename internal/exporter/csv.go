package exporter

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"timme/internal/domain"
)

// WriteCSV always writes the header, including for an empty selection.
func WriteCSV(output io.Writer, data domain.Export) error {
	writer := csv.NewWriter(output)
	header := []string{
		"user_id", "username", "date", "customer_id", "customer",
		"project_id", "project", "start", "end", "duration_minutes", "comment",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("write CSV header: %w", err)
	}
	for _, row := range data.Rows {
		record := []string{
			data.UserID, data.Username, row.Date, row.CustomerID, spreadsheetText(row.Customer),
			row.ProjectID, spreadsheetText(row.Project), row.Start, row.End,
			strconv.Itoa(row.Minutes), spreadsheetText(row.Comment),
		}
		if err := writer.Write(record); err != nil {
			return fmt.Errorf("write CSV entry: %w", err)
		}
	}
	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("flush CSV export: %w", err)
	}
	return nil
}

func spreadsheetText(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && strings.ContainsRune("=+-@", rune(trimmed[0])) {
		return "'" + value
	}
	return value
}
