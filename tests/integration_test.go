package tests

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var rqBin string // Path of the built rq program
const students = "../testdata/students.csv"

// TestMain runs once before all tests: it builds rq one time.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "rq-test-")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	rqBin = filepath.Join(dir, "rq.exe")
	build := exec.Command("go", "build", "-o", rqBin, "../cmd/rq")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Printf("build failed: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type testCase struct {
	name    string
	args    []string
	wantOut string
}

// runRQ runs rq and returns stdout, stderr, and the exit code.
func runRQ(t *testing.T, args ...string) (string, string, int) {
	t.Helper()

	var so, se bytes.Buffer

	cmd := exec.Command(rqBin, args...)
	cmd.Stdout = &so
	cmd.Stderr = &se

	err := cmd.Run()

	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("cannot run rq: %v", err)
		}

		code = ee.ExitCode()
	}

	return so.String(), se.String(), code
}

// TestNormal checks successful queries and their expected output.
func TestNormal(t *testing.T) {
	cases := []testCase{
		{
			name: "example",
			args: []string{
				students,
				"--select", "name",
				"--where", "age > 20 AND city = 'Cairo'",
				"--format", "csv",
			},
			wantOut: "name\nAhmed\nOmar\n",
		},
		{
			name: "all rows",
			args: []string{
				students,
				"--format", "csv",
			},
			wantOut: "name,age,city\nAhmed,22,Cairo\nSara,19,Alex\nOmar,25,Cairo\nMona,30,Giza\n",
		},
		{
			name: "select order",
			args: []string{
				students,
				"--select", "city,name",
				"--format", "csv",
			},
			wantOut: "city,name\nCairo,Ahmed\nAlex,Sara\nCairo,Omar\nGiza,Mona\n",
		},
		{
			name: "OR",
			args: []string{
				students,
				"--select", "name",
				"--where", "city = 'Giza' OR age < 20",
				"--format", "csv",
			},
			wantOut: "name\nSara\nMona\n",
		},
		{
			name: "NOT",
			args: []string{
				students,
				"--select", "name",
				"--where", "NOT city = 'Cairo'",
				"--format", "csv",
			},
			wantOut: "name\nSara\nMona\n",
		},
		{
			name: "no match",
			args: []string{
				students,
				"--where", "age > 100",
				"--format", "csv",
			},
			wantOut: "name,age,city\n",
		},
	}

	for _, c := range cases {
		c := c

		t.Run(c.name, func(t *testing.T) {
			out, stderr, code := runRQ(t, c.args...)

			if code != 0 {
				t.Fatalf(
					"rq failed with exit code %d, stderr: %s",
					code,
					stderr,
				)
			}

			if out != c.wantOut {
				t.Errorf(
					"got %q, want %q",
					out,
					c.wantOut,
				)
			}
		})
	}
}

type errCase struct {
	name     string
	args     []string
	wantExit int
	wantErr  string // text that stderr must contain
}

func TestErrors(t *testing.T) {
	cases := []errCase{
		{"missing file", []string{"../testdata/nofile.csv"}, 1, "cannot open CSV file"},
		{"wrong extension", []string{"../testdata/data.txt"}, 1, "unsupported file type"},
		{"unknown select column", []string{students, "--select", "zzz"}, 1, `unknown column "zzz" in select`},
		{"unknown where column", []string{students, "--where", "salary > 1"}, 2, `unknown column "salary" in condition`},
		{"missing value", []string{students, "--where", "age >"}, 2, "expected value after > at character 5"},
		{"missing parenthesis", []string{students, "--where", "(age > 1"}, 2, "expected )"},
		{"unquoted string", []string{students, "--where", "city = Cairo"}, 2, "must be quoted"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			_, stderr, code := runRQ(t, c.args...)
			if code != c.wantExit {
				t.Errorf("exit code %d, want %d (stderr %q)", code, c.wantExit, stderr)
			}
			if !strings.Contains(stderr, c.wantErr) {
				t.Errorf("stderr %q does not contain %q", stderr, c.wantErr)
			}
			if strings.Contains(stderr, "panic") {
				t.Errorf("the program crashed: %q", stderr)
			}
		})
	}
}

const edgeStudents = "../testdata/students_edge.csv"

// TestCSVEdge checks CSV files with quoted commas and escaped quotes.
func TestCSVEdge(t *testing.T) {
	cases := []testCase{
		{
			name: "read all edge rows",
			args: []string{
				edgeStudents,
				"--format", "csv",
			},
			wantOut: "Name,Age,City\n" +
				"Ahmed,20,Cairo\n" +
				"Sara,22,Alex\n" +
				"Omar,19,Giza\n" +
				"Mona,21,\"New Cairo, Egypt\"\n" +
				"Ali,25,Giza\n" +
				"\"Mai \"\"Mimi\"\" Hassan\",23,Cairo\n",
		},
		{
			name: "select edge columns",
			args: []string{
				edgeStudents,
				"--select", "Name,City",
				"--format", "csv",
			},
			wantOut: "Name,City\n" +
				"Ahmed,Cairo\n" +
				"Sara,Alex\n" +
				"Omar,Giza\n" +
				"Mona,\"New Cairo, Egypt\"\n" +
				"Ali,Giza\n" +
				"\"Mai \"\"Mimi\"\" Hassan\",Cairo\n",
		},
		{
			name: "filter quoted comma",
			args: []string{
				edgeStudents,
				"--select", "Name,City",
				"--where", "City = 'New Cairo, Egypt'",
				"--format", "csv",
			},
			wantOut: "Name,City\nMona,\"New Cairo, Egypt\"\n",
		},
	}

	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			out, stderr, code := runRQ(t, c.args...)

			if code != 0 {
				t.Fatalf("rq failed with exit code %d, stderr: %s", code, stderr)
			}

			if out != c.wantOut {
				t.Errorf("got %q, want %q", out, c.wantOut)
			}
		})
	}
}

const binStudents = "../testdata/students.rqb"

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

type fileCase struct {
	name     string
	file     string
	content  string
	extra    []string
	wantExit int
	wantOut  string
	wantErr  string
}

func TestDataFiles(t *testing.T) {
	const ages = "name,age,city\nAhmed,22,Cairo\nSara,abc,Alex\nOmar,25,Cairo\n"
	const emptyAge = "name,age,city\nAhmed,22,Cairo\nSara,,Alex\nOmar,25,Cairo\n"
	csvOut := []string{"--format", "csv"}
	cases := []fileCase{
		{"empty file", "empty.csv", "", csvOut, 1, "", "empty CSV file"},
		{"header only", "header_only.csv", "a,b\n", csvOut, 0, "a,b\n", ""},
		{"wrong column count", "bad_cols.csv", "a,b\n1,2\n3\n", csvOut, 1, "", "wrong number of columns at line 3"},
		{"crlf endings", "crlf.csv", "name,age\r\nAhmed,22\r\n", csvOut, 0, "name,age\nAhmed,22\n", ""},
		{"empty lines skipped", "blank.csv", "a,b\n\n1,2\n", csvOut, 0, "a,b\n1,2\n", ""},
		{"text in numeric column, no where", "age_abc.csv", ages, csvOut, 0, ages, ""},
		{"text in numeric column, where", "age_abc.csv", ages, []string{"--where", "age > 20", "--format", "csv"}, 1, "", "type mismatch"},
		{"empty value, where", "age_empty.csv", emptyAge, []string{"--where", "age > 20", "--format", "csv"}, 1, "", "type mismatch"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			path := writeTemp(t, c.file, c.content)
			args := append([]string{path}, c.extra...)
			out, stderr, code := runRQ(t, args...)
			if code != c.wantExit {
				t.Fatalf("exit code %d, want %d (stderr %q)", code, c.wantExit, stderr)
			}
			if c.wantErr != "" && !strings.Contains(stderr, c.wantErr) {
				t.Errorf("stderr %q does not contain %q", stderr, c.wantErr)
			}
			if c.wantExit == 0 && out != c.wantOut {
				t.Errorf("got %q, want %q", out, c.wantOut)
			}
			if strings.Contains(stderr, "panic") {
				t.Errorf("the program crashed: %q", stderr)
			}
		})
	}
}

func TestBinary(t *testing.T) {
	query := []string{"--select", "name", "--where", "age > 20 AND city = 'Cairo'", "--format", "csv"}

	t.Run("round trip equals csv", func(t *testing.T) {
		csvOut, _, csvCode := runRQ(t, append([]string{students}, query...)...)
		binOut, binErr, binCode := runRQ(t, append([]string{binStudents}, query...)...)
		if csvCode != 0 || binCode != 0 {
			t.Fatalf("exit codes csv=%d bin=%d, stderr %q", csvCode, binCode, binErr)
		}
		if csvOut != binOut {
			t.Errorf("csv %q differs from binary %q", csvOut, binOut)
		}
		if binOut != "name\nAhmed\nOmar\n" {
			t.Errorf("got %q", binOut)
		}
	})

	data, err := os.ReadFile(binStudents)
	if err != nil {
		t.Fatal(err)
	}

	flipped := append([]byte(nil), data...)
	flipped[100] ^= 0xFF

	cases := []struct {
		name    string
		content []byte
		wantErr string
	}{
		{"flipped byte", flipped, "CRC32 checksum mismatch"},
		{"truncated file", data[:100], ""},
		{"extra bytes", append(append([]byte(nil), data...), 0x00), ""},
		{"wrong magic", []byte("this is not a binary table"), ""},
		{"empty file", []byte{}, ""},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			path := writeTemp(t, "bad.rqb", string(c.content))
			_, stderr, code := runRQ(t, path, "--format", "csv")
			if code != 1 {
				t.Errorf("exit code %d, want 1 (stderr %q)", code, stderr)
			}
			if c.wantErr != "" && !strings.Contains(stderr, c.wantErr) {
				t.Errorf("stderr %q does not contain %q", stderr, c.wantErr)
			}
			if !strings.HasPrefix(stderr, "error:") {
				t.Errorf("stderr %q does not start with error:", stderr)
			}
			if strings.Contains(stderr, "panic") {
				t.Errorf("the program crashed: %q", stderr)
			}
		})
	}
}

// TestLargeFile checks that rq can read a big CSV file row by row.
func TestLargeFile(t *testing.T) {
	const rows = 200000

	path := filepath.Join(t.TempDir(), "large.csv")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}

	w := bufio.NewWriter(f)
	w.WriteString("id,name,city\n")
	for i := 1; i <= rows; i++ {
		w.WriteString(strconv.Itoa(i) + ",student" + strconv.Itoa(i) + ",Cairo\n")
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	t.Run("all rows", func(t *testing.T) {
		out, stderr, code := runRQ(t, path, "--format", "csv")
		if code != 0 {
			t.Fatalf("exit code %d, stderr: %s", code, stderr)
		}
		lines := strings.Count(out, "\n")
		if lines != rows+1 {
			t.Errorf("got %d lines, want %d", lines, rows+1)
		}
	})

	t.Run("last row", func(t *testing.T) {
		out, stderr, code := runRQ(t, path, "--select", "name", "--where", "id = 200000", "--format", "csv")
		if code != 0 {
			t.Fatalf("exit code %d, stderr: %s", code, stderr)
		}
		if out != "name\nstudent200000\n" {
			t.Errorf("got %q", out)
		}
	})

	t.Run("no match", func(t *testing.T) {
		out, stderr, code := runRQ(t, path, "--where", "id > 200000", "--format", "csv")
		if code != 0 {
			t.Fatalf("exit code %d, stderr: %s", code, stderr)
		}
		if out != "id,name,city\n" {
			t.Errorf("got %q", out)
		}
	})
}

// TestFormats checks the json and table output formats.
func TestFormats(t *testing.T) {
	cases := []testCase{
		{
			name:    "json",
			args:    []string{students, "--format", "json"},
			wantOut: `{"columns":["name","age","city"],"rows":[["Ahmed","22","Cairo"],["Sara","19","Alex"],["Omar","25","Cairo"],["Mona","30","Giza"]],"error":null}` + "\n",
		},
		{
			name:    "table",
			args:    []string{students, "--select", "name,age", "--format", "table"},
			wantOut: "name   age\nAhmed  22\nSara   19\nOmar   25\nMona   30\n",
		},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			out, stderr, code := runRQ(t, c.args...)
			if code != 0 {
				t.Fatalf("exit code %d, stderr: %s", code, stderr)
			}
			if out != c.wantOut {
				t.Errorf("got %q, want %q", out, c.wantOut)
			}
		})
	}
}

// TestOperators checks every comparison operator, parentheses, and a binary file.
func TestOperators(t *testing.T) {
	cases := []testCase{
		{"parentheses", []string{students, "--select", "name", "--where", "(city = 'Giza' OR age < 20) AND age > 19", "--format", "csv"}, "name\nMona\n"},
		{"not equal", []string{students, "--select", "name", "--where", "age != 22", "--format", "csv"}, "name\nSara\nOmar\nMona\n"},
		{"less or equal", []string{students, "--select", "name", "--where", "age <= 22", "--format", "csv"}, "name\nAhmed\nSara\n"},
		{"greater or equal", []string{students, "--select", "name", "--where", "age >= 25", "--format", "csv"}, "name\nOmar\nMona\n"},
		{"binary with where", []string{binStudents, "--select", "name", "--where", "age > 20", "--format", "csv"}, "name\nAhmed\nOmar\nMona\n"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			out, stderr, code := runRQ(t, c.args...)
			if code != 0 {
				t.Fatalf("exit code %d, stderr: %s", code, stderr)
			}
			if out != c.wantOut {
				t.Errorf("got %q, want %q", out, c.wantOut)
			}
		})
	}
}
