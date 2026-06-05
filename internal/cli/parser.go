package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Command represents the parsed command-line arguments
type Command struct {
	File      string
	Operation Operation
	Limit     int
	Columns   []string
	Filter    *FilterSpec
	Output    OutputFormat
	Pretty    bool
}

// Operation represents the type of operation to perform
type Operation string

const (
	OpNone   Operation = ""
	OpLimit  Operation = "limit"
	OpSelect Operation = "select"
	OpFilter Operation = "filter"
)

// FilterSpec holds filter parameters
type FilterSpec struct {
	Column string
	Value  string
}

// OutputFormat represents the output format
type OutputFormat string

const (
	FormatTable   OutputFormat = "table"
	FormatCSV     OutputFormat = "csv"
	FormatMarkdown OutputFormat = "markdown"
	FormatPretty  OutputFormat = "pretty"
)

// ParseError represents a parsing error
type ParseError struct {
	Message string
	Flag    string
}

func (e *ParseError) Error() string {
	if e.Flag != "" {
		return fmt.Sprintf("error parsing '%s': %s", e.Flag, e.Message)
	}
	return e.Message
}

// Parser handles command-line argument parsing
type Parser struct {
	args []string
	pos  int
}

// NewParser creates a new parser
func NewParser(args []string) *Parser {
	return &Parser{
		args: args,
		pos:  0,
	}
}

// Parse parses the command-line arguments
func (p *Parser) Parse() (*Command, error) {
	if len(p.args) == 0 {
		return nil, &ParseError{Message: "no file specified"}
	}

	cmd := &Command{
		File:      p.args[0],
		Operation: OpNone,
		Limit:     -1, // -1 means not set
		Columns:   []string{},
		Output:    FormatTable,
		Pretty:    false,
	}

	p.pos = 1 // Skip file name

	for p.pos < len(p.args) {
		arg := p.args[p.pos]
		
		switch arg {
		case "--limit", "-l":
			if err := p.parseLimit(cmd); err != nil {
				return nil, err
			}
			
		case "--col", "-c":
			if err := p.parseColumns(cmd); err != nil {
				return nil, err
			}
			
		case "--filter", "-f":
			if err := p.parseFilter(cmd); err != nil {
				return nil, err
			}
			
		case "--output", "-o":
			if err := p.parseOutput(cmd); err != nil {
				return nil, err
			}
			
		case "--pretty", "-p":
			cmd.Pretty = true
			cmd.Output = FormatPretty
			p.pos++
			
		case "--markdown", "-m":
			cmd.Output = FormatMarkdown
			p.pos++
			
		case "--csv":
			cmd.Output = FormatCSV
			p.pos++
			
		case "--help", "-h":
			return nil, &ParseError{Message: HelpText()}
			
		default:
			return nil, &ParseError{
				Message: fmt.Sprintf("unknown flag: %s", arg),
				Flag:    arg,
			}
		}
	}

	// Validate command
	if err := p.validate(cmd); err != nil {
		return nil, err
	}

	return cmd, nil
}

func (p *Parser) parseLimit(cmd *Command) error {
	if p.pos+1 >= len(p.args) {
		return &ParseError{
			Message: "missing value for --limit",
			Flag:    "--limit",
		}
	}
	
	p.pos++
	limitStr := p.args[p.pos]
	
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		return &ParseError{
			Message: fmt.Sprintf("invalid limit value: %s", limitStr),
			Flag:    "--limit",
		}
	}
	
	if limit < 0 {
		return &ParseError{
			Message: "limit must be a positive number",
			Flag:    "--limit",
		}
	}
	
	cmd.Limit = limit
	cmd.Operation = OpLimit
	p.pos++
	return nil
}

func (p *Parser) parseColumns(cmd *Command) error {
	if p.pos+1 >= len(p.args) {
		return &ParseError{
			Message: "missing value for --col",
			Flag:    "--col",
		}
	}
	
	p.pos++
	colStr := p.args[p.pos]
	
	// Split by comma and trim whitespace
	cols := strings.Split(colStr, ",")
	for i, col := range cols {
		cols[i] = strings.TrimSpace(col)
		if cols[i] == "" {
			return &ParseError{
				Message: "empty column name",
				Flag:    "--col",
			}
		}
	}
	
	cmd.Columns = cols
	cmd.Operation = OpSelect
	p.pos++
	return nil
}

func (p *Parser) parseFilter(cmd *Command) error {
	if p.pos+2 >= len(p.args) {
		return &ParseError{
			Message: "missing filter parameters: --filter <column> <value>",
			Flag:    "--filter",
		}
	}
	
	p.pos++
	column := p.args[p.pos]
	p.pos++
	value := p.args[p.pos]
	
	if column == "" {
		return &ParseError{
			Message: "empty column name in filter",
			Flag:    "--filter",
		}
	}
	
	cmd.Filter = &FilterSpec{
		Column: column,
		Value:  value,
	}
	cmd.Operation = OpFilter
	p.pos++
	return nil
}

func (p *Parser) parseOutput(cmd *Command) error {
	if p.pos+1 >= len(p.args) {
		return &ParseError{
			Message: "missing value for --output",
			Flag:    "--output",
		}
	}
	
	p.pos++
	format := strings.ToLower(p.args[p.pos])
	
	switch format {
	case "table":
		cmd.Output = FormatTable
	case "csv":
		cmd.Output = FormatCSV
	case "markdown", "md":
		cmd.Output = FormatMarkdown
	case "pretty":
		cmd.Output = FormatPretty
		cmd.Pretty = true
	default:
		return &ParseError{
			Message: fmt.Sprintf("unknown output format: %s (valid: table, csv, markdown, pretty)", format),
			Flag:    "--output",
		}
	}
	
	p.pos++
	return nil
}

func (p *Parser) validate(cmd *Command) error {
	// File must exist (will be checked by caller)
	if cmd.File == "" {
		return errors.New("no file specified")
	}
	
	// Validate limit
	if cmd.Limit == 0 {
		return errors.New("limit must be greater than 0")
	}
	
	// Validate columns
	for _, col := range cmd.Columns {
		if col == "" {
			return errors.New("empty column name in select")
		}
	}
	
	return nil
}

func HelpText() string {
	return `
GROQ - CSV Query Tool

Usage:
  groq <file> [options]

Options:
  --limit, -l <n>          Limit output to first n rows
  --col, -c <col1,col2>    Select specific columns (case-insensitive)
  --filter, -f <col> <val> Filter rows where column equals value
  --output, -o <format>    Output format: table, csv, markdown, pretty
  --pretty, -p             Pretty print with aligned columns
  --markdown, -m           Output as Markdown table
  --csv                    Output as CSV format
  --help, -h               Show this help message

Examples:
  groq data.csv --limit 10
  groq data.csv --col Name,Email,Age
  groq data.csv --filter City NYC --limit 5
  groq data.csv --col Name,Salary --output pretty
  groq data.csv --filter Age 30 --markdown
`
}

// MustParse parses args and panics on error (useful for main)
func MustParse(args []string) *Command {
	parser := NewParser(args)
	cmd, err := parser.Parse()
	if err != nil {
		if parseErr, ok := err.(*ParseError); ok && parseErr.Message == HelpText() {
			fmt.Print(HelpText())
			panic("help shown")
		}
		panic(fmt.Sprintf("parse error: %v", err))
	}
	return cmd
}