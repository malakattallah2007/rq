package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/malakattallah2007/rq/internal/reader"
)

func main() {
	in := flag.String("in", "", "CSV input")
	out := flag.String("out", "", "binary output")
	flag.Parse()
	if *in == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "usage: csv2bin -in input.csv -out output.rqb")
		os.Exit(1)
	}
	if err := reader.WriteBinary(*in, *out); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("converted", *in, "to", *out)
}
