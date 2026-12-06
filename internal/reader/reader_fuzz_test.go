package reader

import (
	"os"
	"testing"
)

func runReaderFuzz(t *testing.T, data []byte, pattern string, open func(string) (Reader, error)) {
	t.Helper()

	tmpFile, err := os.CreateTemp(t.TempDir(), pattern)
	if err != nil {
		t.Fatalf("create temp file: %v", err)
	}
	path := tmpFile.Name()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		t.Fatalf("write temp file: %v", err)
	}
	if err := tmpFile.Close(); err != nil {
		t.Fatalf("close temp file: %v", err)
	}

	r, err := open(path)
	if err != nil {
		return
	}
	defer func() {
		_ = r.Close()
	}()

	for {
		if _, err := r.Next(); err != nil {
			return
		}
	}
}

func FuzzNewBinary(f *testing.F) {
	if seed, err := os.ReadFile("../../testdata/students.rqb"); err == nil {
		f.Add(seed)
	}
	f.Add([]byte(""))
	f.Add([]byte("RQBIN001\x01\x00\x01\x00\x00\x00\x00\x00\x00\x00\x00"))
	f.Add([]byte{0x00, 0x01, 0x02, 0x03, 0xff})

	f.Fuzz(func(t *testing.T, data []byte) {
		runReaderFuzz(t, data, "fuzz-*.rqbin", NewBinary)
	})
}

func FuzzNewCSV(f *testing.F) {
	if seed, err := os.ReadFile("../../testdata/students_edge.csv"); err == nil {
		f.Add(seed)
	}
	f.Add([]byte(""))
	f.Add([]byte("name,age\nAhmed,25\nOmar,30\n"))
	f.Add([]byte("\xef\xbb\xbfcol1,col2\n\"unclosed,val\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		runReaderFuzz(t, data, "fuzz-*.csv", NewCSV)
	})
}
