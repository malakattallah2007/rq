package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "--help" || os.Args[1] == "-h" {
		fmt.Fprintln(os.Stderr, "usage: rq <file> --select cols --where cond --format table|csv|json")
		os.Exit(1)
	}
	file := os.Args[1]
	fs := flag.NewFlagSet("rq", flag.ExitOnError)
	sel := fs.String("select", "", "columns")
	where := fs.String("where", "", "condition")
	format := fs.String("format", "table", "table|csv|json")
	fs.Parse(os.Args[2:])
	fmt.Println(file, *sel, *where, *format)
}
