package tools

import (
    "context"
    "testing"
)

func TestParseParams_ValidJSON(t *testing.T) {
    jsonStr := `{"command": "echo hello"}`
    params, err := ParseParams(jsonStr)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if got := GetString(params, "command"); got != "echo hello" {
        t.Fatalf("expected 'echo hello', got %q", got)
    }
}

func TestParseParams_InvalidJSON(t *testing.T) {
    jsonStr := `{invalid json}`
    if _, err := ParseParams(jsonStr); err == nil {
        t.Fatalf("expected error for invalid JSON, got nil")
    }
}

func TestRunCommandTool_Execute(t *testing.T) {
    tool := &RunCommandTool{}
    params := map[string]any{"command": "echo hello"}
    out, err := tool.Execute(context.Background(), params)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    // The output may contain a trailing newline.
    expected := "hello\n"
    if out != expected && out != "hello" {
        t.Fatalf("expected output %q, got %q", expected, out)
    }
}

func TestRunCommandTool_EmptyCommand(t *testing.T) {
    tool := &RunCommandTool{}
    params := map[string]any{"command": ""}
    if _, err := tool.Execute(context.Background(), params); err == nil {
        t.Fatalf("expected error for empty command, got nil")
    }
}
