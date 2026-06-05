package cli

import (
	"reflect"
	"strings"
	"testing"
)

func TestParser(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		want      *Command
		wantError bool
		errMsg    string
	}{
		{
			name: "basic file only",
			args: []string{"data.csv"},
			want: &Command{
				File:      "data.csv",
				Operation: OpNone,
				Limit:     -1,
				Columns:   []string{},
				Output:    FormatTable,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name: "limit flag",
			args: []string{"data.csv", "--limit", "10"},
			want: &Command{
				File:      "data.csv",
				Operation: OpLimit,
				Limit:     10,
				Columns:   []string{},
				Output:    FormatTable,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name: "select columns",
			args: []string{"data.csv", "--col", "Name,Age,City"},
			want: &Command{
				File:      "data.csv",
				Operation: OpSelect,
				Limit:     -1,
				Columns:   []string{"Name", "Age", "City"},
				Output:    FormatTable,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name: "filter",
			args: []string{"data.csv", "--filter", "City", "NYC"},
			want: &Command{
				File:      "data.csv",
				Operation: OpFilter,
				Limit:     -1,
				Filter: &FilterSpec{
					Column: "City",
					Value:  "NYC",
				},
				Output: FormatTable,
				Pretty: false,
			},
			wantError: false,
		},
		{
			name: "multiple operations - limit and select",
			args: []string{"data.csv", "--limit", "5", "--col", "Name,Email"},
			want: &Command{
				File:      "data.csv",
				Operation: OpSelect, // Last operation wins or combine?
				Limit:     5,
				Columns:   []string{"Name", "Email"},
				Output:    FormatTable,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name: "pretty output",
			args: []string{"data.csv", "--pretty"},
			want: &Command{
				File:      "data.csv",
				Operation: OpNone,
				Limit:     -1,
				Columns:   []string{},
				Output:    FormatPretty,
				Pretty:    true,
			},
			wantError: false,
		},
		{
			name: "markdown output",
			args: []string{"data.csv", "--markdown"},
			want: &Command{
				File:      "data.csv",
				Operation: OpNone,
				Limit:     -1,
				Columns:   []string{},
				Output:    FormatMarkdown,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name: "csv output",
			args: []string{"data.csv", "--csv"},
			want: &Command{
				File:      "data.csv",
				Operation: OpNone,
				Limit:     -1,
				Columns:   []string{},
				Output:    FormatCSV,
				Pretty:    false,
			},
			wantError: false,
		},
		{
			name:      "no file",
			args:      []string{},
			want:      nil,
			wantError: true,
			errMsg:    "no file specified",
		},
		{
			name:      "invalid limit",
			args:      []string{"data.csv", "--limit", "abc"},
			want:      nil,
			wantError: true,
			errMsg:    "invalid limit value",
		},
		{
			name:      "negative limit",
			args:      []string{"data.csv", "--limit", "-5"},
			want:      nil,
			wantError: true,
			errMsg:    "limit must be a positive number",
		},
		{
			name:      "missing limit value",
			args:      []string{"data.csv", "--limit"},
			want:      nil,
			wantError: true,
			errMsg:    "missing value for --limit",
		},
		{
			name:      "missing column value",
			args:      []string{"data.csv", "--col"},
			want:      nil,
			wantError: true,
			errMsg:    "missing value for --col",
		},
		{
			name:      "missing filter values",
			args:      []string{"data.csv", "--filter", "City"},
			want:      nil,
			wantError: true,
			errMsg:    "missing filter parameters",
		},
		{
			name:      "unknown flag",
			args:      []string{"data.csv", "--invalid"},
			want:      nil,
			wantError: true,
			errMsg:    "unknown flag",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parser := NewParser(tt.args)
			got, err := parser.Parse()

			if tt.wantError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
				if tt.errMsg != "" && err != nil {
					if !strings.Contains(err.Error(), tt.errMsg) {
						t.Errorf("Expected error to contain '%s', got '%s'", tt.errMsg, err.Error())
					}
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Expected %+v, got %+v", tt.want, got)
			}
		})
	}
}
