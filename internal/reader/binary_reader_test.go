package reader

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/malakattallah2007/rq/internal/schema"
)

const sampleCSV = "name,age,score\nAlice,20,90.5\nBob,21,87\n"

func fixture(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	in := filepath.Join(dir, "in.csv")
	out := filepath.Join(dir, "out.rqb")
	if err := os.WriteFile(in, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if err := WriteBinary(in, out); err != nil {
		t.Fatal(err)
	}
	return out
}

func readAll(path string) error {
	r, err := NewBinary(path)
	if err != nil {
		return err
	}
	defer r.Close()
	for {
		if _, err := r.Next(); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func TestRoundTrip(t *testing.T) {
	r, err := NewBinary(fixture(t, sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	s := r.Schema()
	if len(s) != 3 || s[0].Type != schema.String || s[1].Type != schema.Int || s[2].Type != schema.Float {
		t.Fatalf("schema mismatch: %#v", s)
	}
	row, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if row[0].S != "Alice" || row[1].I != 20 || row[2].S != "90.5" {
		t.Fatalf("row mismatch: %#v", row)
	}
	row, err = r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if row[2].S != "87" {
		t.Fatalf("row mismatch: %#v", row)
	}
	if _, err = r.Next(); err != io.EOF {
		t.Fatalf("want EOF: %v", err)
	}
}

func TestLeadingZerosKept(t *testing.T) {
	r, err := NewBinary(fixture(t, "id,n\n007,1\n010,2\n"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	row, err := r.Next()
	if err != nil {
		t.Fatal(err)
	}
	if row[0].Type != schema.String || row[0].S != "007" || row[1].Type != schema.Int {
		t.Fatalf("row mismatch: %#v", row)
	}
}

func TestBinaryHeaderOnly(t *testing.T) {
	if err := readAll(fixture(t, "a,b\n")); err != nil {
		t.Fatal(err)
	}
}

func TestTruncationEveryLength(t *testing.T) {
	b, err := os.ReadFile(fixture(t, sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	q := filepath.Join(t.TempDir(), "cut.rqb")
	for n := 0; n < len(b); n++ {
		if err := os.WriteFile(q, b[:n], 0600); err != nil {
			t.Fatal(err)
		}
		if readAll(q) == nil {
			t.Errorf("accepted truncated length %d", n)
		}
	}
}

func TestEveryByteFlipDetected(t *testing.T) {
	b, err := os.ReadFile(fixture(t, sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	q := filepath.Join(t.TempDir(), "bad.rqb")
	for i := range b {
		d := append([]byte(nil), b...)
		d[i] ^= 0x01
		if err := os.WriteFile(q, d, 0600); err != nil {
			t.Fatal(err)
		}
		if readAll(q) == nil {
			t.Errorf("bit flip at byte %d not detected", i)
		}
	}
}

func TestExtraBytesRejected(t *testing.T) {
	b, err := os.ReadFile(fixture(t, sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	q := filepath.Join(t.TempDir(), "extra.rqb")
	if err := os.WriteFile(q, append(b, 0), 0600); err != nil {
		t.Fatal(err)
	}
	if readAll(q) == nil {
		t.Fatal("accepted a file with extra bytes")
	}
}
