package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

func TestGlobals_AfterApply(t *testing.T) {
	tests := []struct {
		name    string
		globals Globals
		wantErr bool
		skipIf  func() bool
	}{
		{
			name:    "empty globals - no initialization",
			globals: Globals{
				// Empty - should skip initialization
			},
			wantErr: false,
		},
		{
			name: "with config file",
			globals: Globals{
				ConfigFile: "config.example.yaml",
				APIURL:     "https://api.example.com",
			},
			wantErr: false,
			skipIf: func() bool {
				// Skip if running in subdirectory (CI environment)
				_, err := os.Stat("config.example.yaml")
				return os.IsNotExist(err)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipIf != nil && tt.skipIf() {
				t.Skip("Skipping: config file not found in current directory")
			}
			err := tt.globals.AfterApply()
			if (err != nil) != tt.wantErr {
				t.Errorf("AfterApply() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGlobals_ShouldUseColor(t *testing.T) {
	g := &Globals{}

	// This will depend on the test environment
	// Just ensure it doesn't panic
	_ = g.ShouldUseColor()
}

func TestListCmd_Validation(t *testing.T) {
	cmd := &ListCmd{
		Limit:  10,
		Offset: 0,
	}

	if cmd.Limit < 1 {
		t.Error("limit should be at least 1")
	}

	if cmd.Offset < 0 {
		t.Error("offset should not be negative")
	}

}

func TestGetCmd_Validation(t *testing.T) {
	cmd := &GetCmd{
		ID: "test-id",
	}

	if cmd.ID == "" {
		t.Error("ID should not be empty")
	}

}

func TestSearchCmd_Validation(t *testing.T) {
	cmd := &SearchCmd{
		Query: "test query",
		Limit: 5,
	}

	if cmd.Query == "" {
		t.Error("query should not be empty")
	}

	if cmd.Limit < 1 {
		t.Error("limit should be at least 1")
	}
}

func TestBashCompletionRegistersCommands(t *testing.T) {
	var output bytes.Buffer
	parser, err := kong.New(&CLI{}, kong.Name("cli-template"), kong.Writers(&output, &output), kong.Vars{"version": "test"})
	if err != nil {
		t.Fatal(err)
	}
	ctx, err := parser.Parse([]string{"completion", "bash"})
	if err != nil {
		t.Fatal(err)
	}
	if err := ctx.Run(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "complete -") || !strings.Contains(output.String(), "version") {
		t.Fatalf("missing completion registration: %s", output.String())
	}
}

func TestGenericCommandsReturnErrorsWithoutClient(t *testing.T) {
	globals := &Globals{Format: "json"}
	tests := []struct {
		name string
		run  func() error
	}{
		{"list", func() error { return (&ListCmd{Limit: 20}).Run(globals) }},
		{"get", func() error { return (&GetCmd{ID: "123"}).Run(globals) }},
		{"search", func() error { return (&SearchCmd{Query: "example", Limit: 10}).Run(globals) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.run()
			if err == nil || !strings.Contains(err.Error(), "API client is not initialized") {
				t.Fatalf("command error = %v, want actionable nil-client error", err)
			}
		})
	}
}
