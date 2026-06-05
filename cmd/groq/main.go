package main

import (
	"fmt"
	"log"
	"os"

	"github.com/princej02/groq/internal/cli"
	"github.com/princej02/groq/internal/csv"
	"github.com/princej02/groq/internal/csv/transform"
	"github.com/princej02/groq/internal/output"
)

func main() {
	parser := cli.NewParser(os.Args[1:])
	cmd, err := parser.Parse()
	if err != nil {
		if parseErr, ok := err.(*cli.ParseError); ok {
			fmt.Fprintln(os.Stderr, err)
			if parseErr.Message == "no file specified" || parseErr.Flag == "--help" {
				fmt.Print(cli.HelpText())
			}
			os.Exit(1)
		}
		log.Fatal(err)
	}

	// Read CSV file
	rows := csv.Read(cmd.File) // Implement your CSV reading function

	// Apply operations in order
	if len(cmd.Columns) > 0 {
		result, err := transform.Select(rows, cmd.Columns)
		if err != nil {
			log.Fatalf("Select error: %v", err)
		}
		rows = result
	}

	if cmd.Filter != nil {
		result, err := transform.Filter(rows, cmd.Filter.Column, transform.OpEqual, cmd.Filter.Value)
		if err != nil {
			log.Fatalf("Filter error: %v", err)
		}
		rows = result
	}

	if cmd.Limit > 0 {
		rows = transform.Limit(rows, cmd.Limit)
	}

	// Output results
	switch cmd.Output {
	case cli.FormatCSV:
		output.PrintCSVStyle(rows)
	case cli.FormatMarkdown:
		output.PrintMarkdownTable(rows)
	case cli.FormatPretty:
		output.PrettyPrint(rows)
	default:
		output.PrintTable(rows)
	}
}