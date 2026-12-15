package services

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

type ParsedCSV struct {
	Headers []string
	Rows    []map[string]string
}

func normalizeHeaderCell(s string) string {
	cleaned := strings.TrimPrefix(strings.TrimSpace(s), "\ufeff")
	return strings.TrimSpace(cleaned)
}

// ReadTemplateHeader reads only the first (header) row from an S3 template reader.
func ReadTemplateHeader(r io.Reader) ([]string, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	rawHeader, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read template header: %w", err)
	}
	if len(rawHeader) == 0 {
		return nil, errors.New("template header is empty")
	}

	headers := make([]string, len(rawHeader))
	for i, h := range rawHeader {
		norm := normalizeHeaderCell(h)
		if norm == "" {
			return nil, fmt.Errorf("template header has empty column at index %d", i)
		}
		headers[i] = norm
	}
	return headers, nil
}

// ParseCSVAgainstHeader validates the uploaded CSV's header against expectedHeaders
// and returns all data rows mapped by column name (including 1-based line numbers via "_line").
func ParseCSVAgainstHeader(r io.Reader, expectedHeaders []string) (*ParsedCSV, error) {
	if len(expectedHeaders) == 0 {
		return nil, errors.New("expected headers cannot be empty")
	}

	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	actualHeader, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}
	if len(actualHeader) != len(expectedHeaders) {
		return nil, fmt.Errorf(
			"header column count mismatch: got %d, expected %d (%s)",
			len(actualHeader),
			len(expectedHeaders),
			strings.Join(expectedHeaders, ","),
		)
	}

	for i, exp := range expectedHeaders {
		got := normalizeHeaderCell(actualHeader[i])
		if got != exp {
			return nil, fmt.Errorf(
				"header mismatch at column %d: got %q, expected %q",
				i+1,
				got,
				exp,
			)
		}
	}

	var rows []map[string]string
	lineNum := 1 // header is line 1

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("line %d: malformed CSV row: %w", lineNum+1, err)
		}
		lineNum++

		// Skip completely blank lines
		allEmpty := true
		for _, cell := range record {
			if strings.TrimSpace(cell) != "" {
				allEmpty = false
				break
			}
		}
		if allEmpty {
			continue
		}

		if len(record) != len(expectedHeaders) {
			return nil, fmt.Errorf(
				"line %d: column count mismatch: got %d, expected %d",
				lineNum,
				len(record),
				len(expectedHeaders),
			)
		}

		row := make(map[string]string, len(expectedHeaders)+1)
		row["_line"] = fmt.Sprintf("%d", lineNum)
		for i, col := range expectedHeaders {
			row[col] = strings.TrimSpace(record[i])
		}
		rows = append(rows, row)
	}

	return &ParsedCSV{
		Headers: expectedHeaders,
		Rows:    rows,
	}, nil
}
