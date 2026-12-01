package exporter

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"

	"timme/internal/app"
	"timme/internal/domain"
)

func sampleExport() domain.Export {
	return domain.Export{Username: "alice", UserID: "A001", Period: "2026-12", Minutes: 90, Rows: []domain.ExportRow{
		{Date: "2026-12-01", Start: "08:00", End: "09:30", Minutes: 90, CustomerID: "C001", Customer: "Acme, Ltd", ProjectID: "P001", Project: "Consulting", Comment: "Review \"Åäö\""},
	}}
}

func TestCSVRecords(t *testing.T) {
	t.Parallel()
	data := sampleExport()
	var output bytes.Buffer
	if err := WriteCSV(&output, data); err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(&output).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"user_id", "username", "date", "customer_id", "customer", "project_id", "project", "start", "end", "duration_minutes", "comment"},
		{"A001", "alice", "2026-12-01", "C001", "Acme, Ltd", "P001", "Consulting", "08:00", "09:30", "90", "Review \"Åäö\""},
	}
	if !reflect.DeepEqual(records, want) {
		t.Fatalf("CSV = %#v, want %#v", records, want)
	}
	data.Rows = nil
	if err := WriteCSV(&output, data); err != nil {
		t.Fatal(err)
	}
	records, err = csv.NewReader(&output).ReadAll()
	if err != nil || !reflect.DeepEqual(records, want[:1]) {
		t.Fatalf("empty CSV = %#v, %v", records, err)
	}
}

func TestCSVSpreadsheetText(t *testing.T) {
	t.Parallel()
	for _, value := range []string{"=SUM(A1)", "+1", "-1", "@SUM(A1)", "  =1", "\t+1"} {
		data := sampleExport()
		data.Rows[0].Customer, data.Rows[0].Project, data.Rows[0].Comment = value, value, value
		var output bytes.Buffer
		if err := WriteCSV(&output, data); err != nil {
			t.Fatal(err)
		}
		records, err := csv.NewReader(&output).ReadAll()
		if err != nil {
			t.Fatal(err)
		}
		for _, column := range []int{4, 6, 10} {
			if records[1][column] != "'"+value {
				t.Errorf("unsafe cell %q", records[1][column])
			}
		}
	}
}

func TestTextPrinterPages(t *testing.T) {
	t.Parallel()
	data := sampleExport()
	data.Username = strings.Repeat("a", 64)
	data.Filter = "CUSTOMER " + strings.Repeat("Long name ", 12)
	row := data.Rows[0]
	row.Comment = strings.Repeat("Long mixed case comment åäö ", 20)
	data.Rows = make([]domain.ExportRow, 120)
	for i := range data.Rows {
		data.Rows[i] = row
	}
	data.Minutes = len(data.Rows) * 90
	var output bytes.Buffer
	if err := WriteText(&output, data); err != nil {
		t.Fatal(err)
	}
	text := output.String()
	if text != strings.ToUpper(text) || strings.ContainsRune(text, '\x1b') || !strings.Contains(text, "TOTAL HOURS: 180:00") {
		t.Fatalf("invalid report text: %q", text)
	}
	pages := strings.Split(text, "\f")
	if len(pages) < 2 {
		t.Fatal("long report has no page breaks")
	}
	for _, page := range pages {
		lines := strings.Split(strings.TrimSuffix(page, "\r\n"), "\r\n")
		if len(lines) > reportLines || !strings.HasPrefix(page, "TIMME - TIME REPORT") {
			t.Fatalf("invalid page: %d lines, %q", len(lines), page)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > reportWidth || strings.ContainsAny(line, "\r\n") {
				t.Errorf("invalid line: %q", line)
			}
		}
	}
	if strings.Count(text, "LONG MIXED CASE ...") != len(data.Rows) || strings.Count(text, "2026-12-01") != len(data.Rows) {
		t.Fatal("report dropped or repeated entry data")
	}
}

func TestTextEntryColumns(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		name         string
		customer     string
		project      string
		comment      string
		wantCustomer string
		wantProject  string
		wantComment  string
	}{
		{
			name:     "short",
			customer: "Acme", project: "Work", comment: "Review",
			wantCustomer: "ACME           ", wantProject: "WORK           ", wantComment: "REVIEW             ",
		},
		{
			name:     "exact width",
			customer: "abcdefghijklmno", project: "123456789012345", comment: "1234567890123456789",
			wantCustomer: "ABCDEFGHIJKLMNO", wantProject: "123456789012345", wantComment: "1234567890123456789",
		},
		{
			name:     "truncated",
			customer: "abcdefghijklmnop", project: "1234567890123456", comment: "12345678901234567890",
			wantCustomer: "ABCDEFGHIJKL...", wantProject: "123456789012...", wantComment: "1234567890123456...",
		},
		{
			name:     "Unicode",
			customer: "Åäö", project: "界界界界界界界界", comment: "Åäö",
			wantCustomer: "ÅÄÖ            ", wantProject: "界界界界界界...", wantComment: "ÅÄÖ                ",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := sampleExport()
			data.Rows[0].Customer = test.customer
			data.Rows[0].Project = test.project
			data.Rows[0].Comment = test.comment
			var output bytes.Buffer
			if err := WriteText(&output, data); err != nil {
				t.Fatal(err)
			}
			entryLines := []string{}
			for _, line := range strings.Split(output.String(), "\r\n") {
				if strings.HasPrefix(line, "2026-12-01") {
					entryLines = append(entryLines, line)
				}
				if strings.Contains(line, "CUSTOMER:") || strings.Contains(line, "PROJECT:") || strings.Contains(line, "COMMENT:") {
					t.Fatalf("additional detail line: %q", line)
				}
			}
			if len(entryLines) != 1 {
				t.Fatalf("want one entry row, got %q", entryLines)
			}
			line := entryLines[0]
			if !utf8.ValidString(line) || ansi.StringWidth(line) != 80 {
				t.Fatalf("invalid entry row: %q", line)
			}
			wantPrefix := "2026-12-01 08:00-09:30  1:30 "
			want := wantPrefix + test.wantCustomer + " " + test.wantProject + " " + test.wantComment
			if line != want {
				t.Fatalf("row = %q, want %q", line, want)
			}
			for _, id := range []string{data.UserID, data.Rows[0].CustomerID, data.Rows[0].ProjectID} {
				if strings.Contains(output.String(), id) {
					t.Errorf("report contains ID %q", id)
				}
			}
		})
	}
}

func TestEmptyTextReport(t *testing.T) {
	t.Parallel()
	var output bytes.Buffer
	if err := WriteText(&output, domain.Export{Username: "alice", Period: "2026"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "NO ENTRIES\r\n") || !strings.Contains(output.String(), "TOTAL ENTRIES: 0    TOTAL HOURS: 0:00    TOTAL MINUTES: 0") {
		t.Fatalf("empty report: %q", output.String())
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWritersReturnErrors(t *testing.T) {
	t.Parallel()
	for _, write := range []func(io.Writer, domain.Export) error{WriteCSV, WriteText} {
		if err := write(failingWriter{}, sampleExport()); !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("writer error = %v", err)
		}
	}
}

type entrySource struct {
	options app.ExportOptions
	calls   int
	err     error
}

func (s *entrySource) Export(_ context.Context, options app.ExportOptions) (domain.Export, error) {
	s.options, s.calls = options, s.calls+1
	return sampleExport(), s.err
}

func TestCommandArguments(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"entries", "--period", "2026", "--project", "P001"},
		{"entries", "--period", "2026-12", "--customer", "Acme, Ltd", "--format", "text"},
	} {
		source := &entrySource{}
		command := NewCommand(source)
		var output bytes.Buffer
		command.SetArgs(args)
		command.SetOut(&output)
		if err := command.ExecuteContext(t.Context()); err != nil || source.calls != 1 || output.Len() == 0 {
			t.Fatalf("command %q: calls=%d, error=%v", args, source.calls, err)
		}
		if source.options.Period != args[2] {
			t.Errorf("options: %+v", source.options)
		}
	}
	for _, args := range [][]string{
		{}, {"entries"}, {"unknown"}, {"entries", "extra"},
		{"entries", "--period", "2026", "--format", "pdf"},
		{"entries", "--period", "2026", "--project", "P001", "--customer", "C001"},
		{"entries", "--period", "2026", "--project="},
		{"entries", "--period", "2026", "--customer", " "},
		{"entries", "--month", "2026-12"},
		{"entries", "--period", "2026", "--user", "bob"},
	} {
		source := &entrySource{}
		command := NewCommand(source)
		var output bytes.Buffer
		command.SetArgs(args)
		command.SetOut(&output)
		if err := command.ExecuteContext(t.Context()); err == nil || source.calls != 0 || output.Len() != 0 {
			t.Errorf("invalid command %q: calls=%d, output=%q, error=%v", args, source.calls, output.String(), err)
		}
	}
}

func TestCommandOperationErrors(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		err       error
		output    io.Writer
		operation bool
	}{
		{domain.Invalid("invalid period"), io.Discard, false},
		{io.ErrUnexpectedEOF, io.Discard, true},
		{nil, failingWriter{}, true},
	} {
		command := NewCommand(&entrySource{err: test.err})
		command.SetArgs([]string{"entries", "--period", "2026"})
		command.SetOut(test.output)
		err := command.ExecuteContext(t.Context())
		var operation *OperationError
		if err == nil || errors.As(err, &operation) != test.operation {
			t.Errorf("error = %v, want operation=%t", err, test.operation)
		}
	}
}
