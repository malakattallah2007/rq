
package reader

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/malakattallah2007/rq/internal/schema"
)

type CSVReader struct {
	file   *os.File
	reader *csv.Reader
	schema []schema.Column
}

func NewCSV(path string) (Reader, error) {
	file, err := os.Open(path)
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

	csvReader := csv.NewReader(buffered)
	csvReader.FieldsPerRecord = -1
	csvReader.LazyQuotes = false
	csvReader.TrimLeadingSpace = false

	header, err := csvReader.Read()
	if err != nil {
		file.Close()

		if errors.Is(err, io.EOF) {
			return nil, errors.New("empty CSV file: header is missing")
		}

		return nil, fmt.Errorf("invalid CSV header: %w", err)
	}

	columns := make([]schema.Column, len(header))

	for i, name := range header {
		columns[i] = schema.Column{
			Name: name,
			Type: schema.String,
		}
	}

	return &CSVReader{
		file:   file,
		reader: csvReader,
		schema: columns,
	}, nil
}

func (c *CSVReader) Schema() []schema.Column {
	result := make([]schema.Column, len(c.schema))
	copy(result, c.schema)
	return result
}

func (c *CSVReader) Next() (schema.Row, error) {
	record, err := c.reader.Read()

	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.EOF
		}

		var parseErr *csv.ParseError

		if errors.As(err, &parseErr) {
			return nil, fmt.Errorf(
				"CSV error at line %d: %w",
				parseErr.Line,
				err,
			)
		}

		return nil, err
	}

	if len(record) != len(c.schema) {
		line, _ := c.reader.FieldPos(0)

		return nil, fmt.Errorf(
			"wrong number of columns at line %d: expected %d, got %d",
			line,
			len(c.schema),
			len(record),
		)
	}

	row := make(schema.Row, len(record))

	for i, value := range record {
		row[i] = convertValue(value)
	}

	return row, nil
}

func convertValue(value string) schema.Value {
	if number, err := strconv.ParseInt(value, 10, 64); err == nil {
		return schema.Value{
			Type: schema.Int,
			I:    number,
			S:    value,
		}
	}

	if number, err := strconv.ParseFloat(value, 64); err == nil {
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return schema.Value{
				Type: schema.String,
				S:    value,
			}
		}

		return schema.Value{
			Type: schema.Float,
			F:    number,
			S:    value,
		}
	}

	return schema.Value{
		Type: schema.String,
		S:    value,
	}
}

func (c *CSVReader) Close() error {
	return c.file.Close()
}
