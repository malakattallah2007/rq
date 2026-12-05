import json
import os
import subprocess
import tkinter as tk
from tkinter import filedialog, ttk

RQ_PATH = os.path.join("bin", "rq.exe")
TIMEOUT_SECONDS = 30


def run_rq(file, cols, cond):
    """Run the real rq.exe. Returns (columns, rows, error_message)."""
    if not os.path.exists(RQ_PATH):
        return None, None, (
            "rq.exe not found at " + RQ_PATH +
            ". Build it: go build -o bin/rq.exe ./cmd/rq"
        )
    if not os.path.exists(file):
        return None, None, "File not found: " + file

    args = [RQ_PATH, file, "--format", "json"]
    if cols.strip():
        args += ["--select", cols.strip()]
    if cond.strip():
        args += ["--where", cond.strip()]

    try:
        p = subprocess.run(
            args, capture_output=True, text=True,
            encoding="utf-8", timeout=TIMEOUT_SECONDS,
        )
    except subprocess.TimeoutExpired:
        return None, None, "Timeout: rq took longer than %d seconds" % TIMEOUT_SECONDS
    except OSError as e:
        return None, None, "Could not run rq.exe: " + str(e)

    # Any non-zero exit code is an error: show stderr, ignore stdout.
    if p.returncode != 0:
        msg = p.stderr.strip() or ("rq failed with exit code %d" % p.returncode)
        if p.returncode == 2:
            msg = "Condition problem: " + msg
        elif p.returncode == 1:
            msg = "File or data problem: " + msg
        return None, None, msg

    try:
        data = json.loads(p.stdout)
        return data["columns"], data["rows"], None
    except (ValueError, KeyError) as e:
        return None, None, "Could not read rq output: " + str(e)


class App(tk.Tk):
    def __init__(self):
        super().__init__()
        self.title("rq GUI")
        self.geometry("800x550")

        form = tk.Frame(self)
        form.pack(fill="x", padx=10, pady=10)
        form.columnconfigure(1, weight=1)

        tk.Label(form, text="File").grid(row=0, column=0, sticky="e")
        self.file_var = tk.StringVar()
        tk.Entry(form, textvariable=self.file_var).grid(
            row=0, column=1, sticky="ew", padx=5, pady=3)
        tk.Button(form, text="Browse", command=self.browse).grid(row=0, column=2)

        tk.Label(form, text="Columns").grid(row=1, column=0, sticky="e")
        self.cols_var = tk.StringVar()
        tk.Entry(form, textvariable=self.cols_var).grid(
            row=1, column=1, sticky="ew", padx=5, pady=3)
        tk.Label(form, text="e.g. name,age (empty = all columns)",
                 fg="gray").grid(row=1, column=2, sticky="w")

        tk.Label(form, text="Condition").grid(row=2, column=0, sticky="e")
        self.cond_var = tk.StringVar()
        tk.Entry(form, textvariable=self.cond_var).grid(
            row=2, column=1, sticky="ew", padx=5, pady=3)
        tk.Label(form, text="e.g. age > 20 AND city = 'Cairo'",
                 fg="gray").grid(row=2, column=2, sticky="w")

        self.run_btn = tk.Button(self, text="Run", command=self.run)
        self.run_btn.pack(fill="x", padx=10)

        self.status = tk.Label(self, text="Ready", anchor="w")
        self.status.pack(fill="x", padx=10, pady=(8, 0))
        self.error = tk.Label(self, text="", fg="red", anchor="w",
                              justify="left", wraplength=760)
        self.error.pack(fill="x", padx=10)

        self.tree = ttk.Treeview(self, show="headings")
        self.tree.pack(fill="both", expand=True, padx=10, pady=10)

    def browse(self):
        path = filedialog.askopenfilename(
            filetypes=[("Data files", "*.csv *.rqb"), ("All files", "*.*")])
        if path:
            self.file_var.set(path)

    def clear_table(self):
        self.tree.delete(*self.tree.get_children())
        self.tree["columns"] = ()

    def run(self):
        file = self.file_var.get().strip()
        if not file:
            self.error.config(text="Please choose a file first")
            return
        self.error.config(text="")
        self.status.config(text="Running...")
        self.run_btn.config(state="disabled")
        self.update_idletasks()

        cols, rows, err = run_rq(file, self.cols_var.get(), self.cond_var.get())

        self.run_btn.config(state="normal")
        self.clear_table()
        if err:
            self.error.config(text=err)
            self.status.config(text="Failed")
            return

        self.tree["columns"] = cols
        for c in cols:
            self.tree.heading(c, text=c)
            self.tree.column(c, width=120)
        for r in rows:
            self.tree.insert("", "end", values=r)
        self.status.config(text="Done, rows: %d" % len(rows))


if __name__ == "__main__":
    App().mainloop()