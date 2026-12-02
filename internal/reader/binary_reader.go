package reader

import (
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"hash/crc32"
	"io"
	"math"
	"os"
	"strconv"

	"github.com/malakattallah2007/rq/internal/schema"
)

const magic = "RQBIN001"
const version uint16 = 1
const stringWidth = 256
const maxCols = 256

// Format: magic[8], version[2], column count[2], record count[8], then column metadata (name length[2], type[1], name), fixed records, and CRC32 (4 bytes) over everything preceding it.
type BinaryReader struct {
	f         *os.File
	cols      []schema.Column
	remaining uint64
	h         hash.Hash32
	verified  bool
	closed    bool
}

// hash.Hash32 is imported through crc32.NewIEEE below.
func NewBinary(path string) (Reader, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	fail := func(err error) (Reader, error) { f.Close(); return nil, err }
	var fixed [20]byte
	if _, e = io.ReadFull(f, fixed[:]); e != nil {
		return fail(fmt.Errorf("truncated header: %w", e))
	}
	if string(fixed[:8]) != magic {
		return fail(errors.New("bad magic"))
	}
	if binary.LittleEndian.Uint16(fixed[8:10]) != version {
		return fail(errors.New("unsupported version"))
	}
	n := binary.LittleEndian.Uint16(fixed[10:12])
	if n == 0 || n > maxCols {
		return fail(errors.New("bad column count"))
	}
	count := binary.LittleEndian.Uint64(fixed[12:20])
	h := crc32.NewIEEE()
	h.Write(fixed[:])
	cols := make([]schema.Column, 0, n)
	for i := 0; i < int(n); i++ {
		var m [3]byte
		if _, e = io.ReadFull(f, m[:]); e != nil {
			return fail(e)
		}
		h.Write(m[:])
		ln := binary.LittleEndian.Uint16(m[:2])
		if ln == 0 {
			return fail(errors.New("empty column name"))
		}
		name := make([]byte, ln)
		if _, e = io.ReadFull(f, name); e != nil {
			return fail(e)
		}
		h.Write(name)
		t := schema.Type(m[2])
		if t < schema.Int || t > schema.String {
			return fail(errors.New("bad header type"))
		}
		cols = append(cols, schema.Column{Name: string(name), Type: t})
	}
	offset, _ := f.Seek(0, io.SeekCurrent)
	size := uint64(0)
	for _, c := range cols {
		if c.Type == schema.String {
			size += 2 + stringWidth
		} else {
			size += 8
		}
	}
	info, e := f.Stat()
	if e != nil {
		return fail(e)
	}
	if size > 0 && count > (math.MaxUint64-uint64(offset)-4)/size {
		return fail(errors.New("bad record count/size"))
	}
	expected := uint64(offset) + count*size + 4
	if uint64(info.Size()) != expected {
		return fail(fmt.Errorf("bad file size: expected %d bytes, found %d", expected, info.Size()))
	}
	return &BinaryReader{f: f, cols: cols, remaining: count, h: h}, nil
}
func (b *BinaryReader) Schema() []schema.Column { return append([]schema.Column(nil), b.cols...) }
func (b *BinaryReader) Next() (schema.Row, error) {
	if b.closed {
		return nil, errors.New("reader closed")
	}
	if b.remaining == 0 {
		if !b.verified {
			var stored [4]byte
			if _, e := io.ReadFull(b.f, stored[:]); e != nil {
				return nil, e
			}
			if binary.LittleEndian.Uint32(stored[:]) != b.h.Sum32() {
				b.verified = true
				return nil, errors.New("CRC32 checksum mismatch")
			}
			b.verified = true
		}
		return nil, io.EOF
	}
	row := make(schema.Row, len(b.cols))
	var buf [8]byte
	for i, c := range b.cols {
		switch c.Type {
		case schema.Int:
			if _, e := io.ReadFull(b.f, buf[:]); e != nil {
				return nil, e
			}
			b.h.Write(buf[:])
			v := int64(binary.LittleEndian.Uint64(buf[:]))
			row[i] = schema.Value{Type: schema.Int, I: v, S: strconv.FormatInt(v, 10)}
		case schema.Float:
			if _, e := io.ReadFull(b.f, buf[:]); e != nil {
				return nil, e
			}
			b.h.Write(buf[:])
			v := math.Float64frombits(binary.LittleEndian.Uint64(buf[:]))
			row[i] = schema.Value{Type: schema.Float, F: v, S: strconv.FormatFloat(v, 'g', -1, 64)}
		case schema.String:
			var l [2]byte
			if _, e := io.ReadFull(b.f, l[:]); e != nil {
				return nil, e
			}
			b.h.Write(l[:])
			n := binary.LittleEndian.Uint16(l[:])
			if n > stringWidth {
				return nil, errors.New("invalid string length")
			}
			data := make([]byte, stringWidth)
			if _, e := io.ReadFull(b.f, data); e != nil {
				return nil, e
			}
			b.h.Write(data)
			row[i] = schema.Value{Type: schema.String, S: string(data[:n])}
		}
	}
	b.remaining--
	return row, nil
}
func (b *BinaryReader) Close() error {
	if b.closed {
		return nil
	}
	b.closed = true
	return b.f.Close()
}
