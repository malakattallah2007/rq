
package main

import (
	"errors"
	"fmt"
	"io"
)

func main() {
	csvFile, err := OpenCSV("students.csv")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer csvFile.Close()

	fmt.Println("CSV Header:")
	fmt.Println(csvFile.Header())

	fmt.Println("\nCSV Data:")

	for {
		row, err := csvFile.Next()

		if errors.Is(err, io.EOF) {
			fmt.Println("Finished reading CSV file.")
			break
		}

		if err != nil {
			fmt.Println("Error:", err)
			break
		}

		fmt.Println(row)
	}
}
