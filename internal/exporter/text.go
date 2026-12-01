package exporter

import (
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"

	"timme/internal/domain"
)

const (
	reportWidth = 80
	reportLines = 60
	reportTitle = "TIMME - TIME REPORT"
	reportRow   = "%-10s %-11s %5s %-4s %s %-4s %s %s"
)

// WriteText produces uppercase printer pages with fixed columns and form feeds.
func WriteText(output io.Writer, data domain.Export) error {
	blocks := [][]string{}
	for _, row := range data.Rows {
		blocks = append(blocks, []string{fmt.Sprintf(
			reportRow,
			row.Date,
			row.Start+"-"+row.End,
			clockDuration(row.Minutes),
			row.CustomerID,
			printerColumn(row.Customer, 10),
			row.ProjectID,
			printerColumn(row.Project, 10),
			printerColumn(row.Comment, 19),
		)})
	}
	if len(data.Rows) == 0 {
		blocks = append(blocks, []string{"NO ENTRIES"})
	}
	blocks = append(blocks, []string{
		strings.Repeat("-", reportWidth),
		fmt.Sprintf("TOTAL ENTRIES: %d    TOTAL HOURS: %s    TOTAL MINUTES: %d",
			len(data.Rows), clockDuration(data.Minutes), data.Minutes),
	})
	header := []string{
		reportTitle,
		"PERIOD: " + data.Period,
	}
	header = append(header, wrapped("USER: "+data.Username+"    USER ID: "+data.UserID, reportWidth)...)
	if data.Filter != "" {
		header = append(header, wrapped("FILTER: "+data.Filter, reportWidth)...)
	}
	header = append(header,
		strings.Repeat("=", reportWidth),
		fmt.Sprintf(
			reportRow,
			"DATE",
			"START-END",
			"HOURS",
			"C-ID",
			printerColumn("CUSTOMER", 10),
			"P-ID",
			printerColumn("PROJECT", 10),
			printerColumn("COMMENT", 19),
		),
		strings.Repeat("-", reportWidth),
	)
	capacity := reportLines - len(header) - 2
	if capacity < 1 {
		return fmt.Errorf("text report header exceeds the page size")
	}
	pages := [][]string{{}}
	for _, block := range blocks {
		last := len(pages) - 1
		if len(pages[last]) > 0 && len(pages[last])+len(block) > capacity {
			pages = append(pages, []string{})
		}
		for _, line := range block {
			last = len(pages) - 1
			if len(pages[last]) == capacity {
				pages = append(pages, []string{})
				last++
			}
			pages[last] = append(pages[last], line)
		}
	}
	for page, content := range pages {
		if page > 0 {
			if _, err := io.WriteString(output, "\f"); err != nil {
				return fmt.Errorf("write report page break: %w", err)
			}
		}
		pageHeader := append([]string(nil), header...)
		pageLabel := fmt.Sprintf("PAGE %d OF %d", page+1, len(pages))
		pageHeader[0] = reportTitle + strings.Repeat(" ", max(1, reportWidth-len(reportTitle)-len(pageLabel))) + pageLabel
		pageLines := append(pageHeader, content...)
		pageLines = append(pageLines, "", strings.Repeat("-", reportWidth))
		for _, line := range pageLines {
			if _, err := io.WriteString(output, printerText(line)+"\r\n"); err != nil {
				return fmt.Errorf("write text report: %w", err)
			}
		}
	}
	return nil
}

func clockDuration(minutes int) string { return fmt.Sprintf("%d:%02d", minutes/60, minutes%60) }

func printerColumn(value string, width int) string {
	value = ansi.Truncate(printerText(value), width, "...")
	return value + strings.Repeat(" ", width-ansi.StringWidth(value))
}

func printerText(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return unicode.ToUpper(r)
	}, value)
}

func wrapped(value string, width int) []string {
	text := printerText(value)
	return strings.Split(ansi.Wrap(text, width, ""), "\n")
}
