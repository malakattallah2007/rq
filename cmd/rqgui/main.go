package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const rqPath = `bin\rq.exe`

type result struct {
	Columns []string   `json:"columns"`
	Rows    [][]string `json:"rows"`
}

func runRQ(file, cols, cond string) (*result, string) {
	if _, err := os.Stat(rqPath); err != nil {
		return nil, "rq.exe not found at " + rqPath + ". Build it: go build -o bin/rq.exe ./cmd/rq"
	}
	if _, err := os.Stat(file); err != nil {
		return nil, "File not found: " + file
	}

	args := []string{file, "--format", "json"}
	if strings.TrimSpace(cols) != "" {
		args = append(args, "--select", cols)
	}
	if strings.TrimSpace(cond) != "" {
		args = append(args, "--where", cond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, rqPath, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()

	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nil, "Timeout: rq took longer than 30 seconds"
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			msg := strings.TrimSpace(stderr.String())
			if msg == "" {
				msg = "rq failed with exit code " + strconv.Itoa(exitErr.ExitCode())
			}
			switch exitErr.ExitCode() {
			case 2:
				msg = "Condition problem: " + msg
			case 1:
				msg = "File or data problem: " + msg
			}
			return nil, msg
		}
		return nil, "Could not run rq.exe: " + err.Error()
	}

	var r result
	if err := json.Unmarshal(stdout.Bytes(), &r); err != nil {
		return nil, "Could not read rq output: " + err.Error()
	}
	return &r, ""
}

func main() {
	a := app.New()
	w := a.NewWindow("rq GUI")

	fileEntry := widget.NewEntry()
	fileEntry.SetPlaceHolder("testdata/students.csv")
	selectEntry := widget.NewEntry()
	selectEntry.SetPlaceHolder("name,age (empty = all columns)")
	whereEntry := widget.NewEntry()
	whereEntry.SetPlaceHolder("age > 20 AND city = 'Cairo'")

	status := widget.NewLabel("Ready")
	errorLabel := widget.NewLabel("")
	errorLabel.Wrapping = fyne.TextWrapWord

	var cols []string
	var rows [][]string
	table := widget.NewTable(
		func() (int, int) { return len(rows) + 1, len(cols) },
		func() fyne.CanvasObject { return widget.NewLabel("................") },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			l := o.(*widget.Label)
			if id.Row == 0 {
				l.TextStyle = fyne.TextStyle{Bold: true}
				l.SetText(cols[id.Col])
			} else {
				l.TextStyle = fyne.TextStyle{}
				l.SetText(rows[id.Row-1][id.Col])
			}
		},
	)

	browseBtn := widget.NewButton("Browse", func() {
		d := dialog.NewFileOpen(func(rc fyne.URIReadCloser, err error) {
			if err != nil || rc == nil {
				return
			}
			fileEntry.SetText(rc.URI().Path())
			rc.Close()
		}, w)
		d.Show()
	})

	var runBtn *widget.Button
	runBtn = widget.NewButton("Run", func() {
		file := strings.TrimSpace(fileEntry.Text)
		if file == "" {
			errorLabel.SetText("Please choose a file first")
			return
		}
		errorLabel.SetText("")
		status.SetText("Running...")
		runBtn.Disable()
		go func() {
			r, msg := runRQ(file, selectEntry.Text, whereEntry.Text)
			fyne.Do(func() {
				runBtn.Enable()
				if msg != "" {
					errorLabel.SetText(msg)
					status.SetText("Failed")
					return
				}
				cols, rows = r.Columns, r.Rows
				table.Refresh()
				status.SetText("Done, rows: " + strconv.Itoa(len(rows)))
			})
		}()
	})

	fileRow := container.NewBorder(nil, nil, nil, browseBtn, fileEntry)
	form := widget.NewForm(
		widget.NewFormItem("File", fileRow),
		widget.NewFormItem("Columns", selectEntry),
		widget.NewFormItem("Condition", whereEntry),
	)
	top := container.NewVBox(form, runBtn, status, errorLabel)

	w.SetContent(container.NewBorder(top, nil, nil, nil, table))
	w.Resize(fyne.NewSize(800, 550))
	w.ShowAndRun()
}