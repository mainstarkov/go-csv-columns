package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
)

func run(args []string) error {

	if len(args) < 2 {
		return fmt.Errorf("usage: go-csv-columns FILE COLUMN...")
	}
	file, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	header, err := reader.Read()
	if err != nil {
		return err
	}
	columns := map[string]int{}
	for i, name := range header {
		if _, exists := columns[name]; exists {
			return fmt.Errorf("duplicate header %q", name)
		}
		columns[name] = i
	}
	indices := make([]int, len(args)-1)
	for i, name := range args[1:] {
		pos, ok := columns[name]
		if !ok {
			return fmt.Errorf("unknown column %q", name)
		}
		indices[i] = pos
	}
	writer := csv.NewWriter(os.Stdout)
	if err := writer.Write(args[1:]); err != nil {
		return err
	}
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		selected := make([]string, len(indices))
		for i, pos := range indices {
			selected[i] = row[pos]
		}
		if err := writer.Write(selected); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
