package reader

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/malakattallah2007/rq/internal/schema"
)

func inferTypes(path string) ([]schema.Column, uint64, error) {
	r, err := NewCSV(path)
	if err != nil {
		return nil, 0, err
	}
	defer r.Close()
	cols := r.Schema()
	isInt := make([]bool, len(cols))
	isFloat := make([]bool, len(cols))
	for i := range cols {
		isInt[i], isFloat[i] = true, true
	}
	var count uint64
	for {
		row, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, 0, err
		}
		count++
		for i, v := range row {
			f, perr := strconv.ParseFloat(v.S, 64)
			isInt[i] = isInt[i] && v.Type == schema.Int && strconv.FormatInt(v.I, 10) == v.S
			isFloat[i] = isFloat[i] && v.Type != schema.String && perr == nil && strconv.FormatFloat(f, 'g', -1, 64) == v.S
		}
	}
	for i := range cols {
		switch {
		case count == 0:
			cols[i].Type = schema.String
		case isInt[i]:
			cols[i].Type = schema.Int
		case isFloat[i]:
			cols[i].Type = schema.Float
		default:
			cols[i].Type = schema.String
		}
	}
	return cols, count, nil
}

func writeTo(f *os.File, in string, cols []schema.Column, count uint64) error {
	r, err := NewCSV(in)
	if err != nil {
		return err
	}
	defer r.Close()
	h := crc32.NewIEEE()
	put := func(b []byte) error {
		h.Write(b)
		_, err := f.Write(b)
		return err
	}
	var fixed [20]byte
	copy(fixed[:8], magic)
	binary.LittleEndian.PutUint16(fixed[8:10], version)
	binary.LittleEndian.PutUint16(fixed[10:12], uint16(len(cols)))
	binary.LittleEndian.PutUint64(fixed[12:20], count)
	if err := put(fixed[:]); err != nil {
		return err
	}
	for _, c := range cols {
		m := binary.LittleEndian.AppendUint16(nil, uint16(len(c.Name)))
		m = append(m, byte(c.Type))
		m = append(m, c.Name...)
		if err := put(m); err != nil {
			return err
		}
	}
	for {
		row, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		for i, v := range row {
			var b []byte
			switch cols[i].Type {
			case schema.Int:
				b = binary.LittleEndian.AppendUint64(nil, uint64(v.I))
			case schema.Float:
				x, _ := strconv.ParseFloat(v.S, 64)
				b = binary.LittleEndian.AppendUint64(nil, math.Float64bits(x))
			default:
				if len(v.S) > stringWidth {
					return fmt.Errorf("value in column %q is longer than %d bytes", cols[i].Name, stringWidth)
				}
				b = make([]byte, 2+stringWidth)
				binary.LittleEndian.PutUint16(b, uint16(len(v.S)))
				copy(b[2:], v.S)
			}
			if err := put(b); err != nil {
				return err
			}
		}
	}
	_, err = f.Write(binary.LittleEndian.AppendUint32(nil, h.Sum32()))
	return err
}

func WriteBinary(in, out string) error {
	if in == out {
		return errors.New("input and output must be different files")
	}
	cols, count, err := inferTypes(in)
	if err != nil {
		return err
	}
	if len(cols) > maxCols {
		return fmt.Errorf("too many columns: %d (max %d)", len(cols), maxCols)
	}
	for _, c := range cols {
		if c.Name == "" || len(c.Name) > 65535 {
			return errors.New("column names must be 1 to 65535 bytes")
		}
	}
	tmp := out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	err = writeTo(f, in, cols, count)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, out)
}
