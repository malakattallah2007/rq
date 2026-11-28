
package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
)

type CSVReader struct {
	file   *os.File
	reader *csv.Reader
	header []string
}

func OpenCSV(filename string) (*CSVReader, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, fmt.Errorf("cannot open CSV file: %w", err)
	}

	buffered := bufio.NewReader(file)

	// Remove UTF-8 BOM if present.
	bom := []byte{0xEF, 0xBB, 0xBF}
	firstBytes, _ := buffered.Peek(3)

	if bytes.Equal(firstBytes, bom) {
		_, _ = buffered.Discard(3)
	}

	reader := csv.NewReader(buffered)
	reader.FieldsPerRecord = 0
	reader.LazyQuotes = false
	reader.TrimLeadingSpace = false

	header, err := reader.Read()
	if err != nil {
		file.Close()

		if errors.Is(err, io.EOF) {
			return nil, errors.New("empty CSV file: header is missing")
		}

		return nil, fmt.Errorf("invalid CSV header: %w", err)
	}

	return &CSVReader{
		file:   file,
		reader: reader,
		header: header,
	}, nil
}

func (c *CSVReader) Header() []string {
	result := make([]string, len(c.header))
	copy(result, c.header)
	return result
}

func (c *CSVReader) Next() ([]string, error) {
	row, err := c.reader.Read()

	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.EOF
		}

		var parseErr *csv.ParseError

		if errors.As(err, &parseErr) {
			if errors.Is(parseErr.Err, csv.ErrFieldCount) {
				return nil, fmt.Errorf(
					"wrong number of columns at line %d: expected %d, got %d",
					parseErr.StartLine,
					len(c.header),
					len(row),
				)
			}

			return nil, fmt.Errorf(
				"CSV error at line %d: %w",
				parseErr.Line,
				err,
			)
		}

		return nil, err
	}

	return row, nil
}

func (c *CSVReader) Close() error {
	return c.file.Close()
}
