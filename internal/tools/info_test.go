package tools

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/portertech/filesystem-mcp-server/internal/registry"
)

func TestHandleGetFileInfoCharacterCount(t *testing.T) {
	tests := []struct {
		name          string
		content       string
		expectedCount any
	}{
		{
			name:          "empty file",
			content:       "",
			expectedCount: float64(0),
		},
		{
			name:          "normal text",
			content:       "Hello world",
			expectedCount: float64(11),
		},
		{
			name:          "exactly 100000 characters",
			content:       strings.Repeat("a", 100000),
			expectedCount: float64(100000),
		},
		{
			name:          "over 100000 characters",
			content:       strings.Repeat("a", 100001),
			expectedCount: ">100000",
		},
		{
			name:          "unicode characters",
			content:       strings.Repeat("é", 50000),
			expectedCount: float64(50000),
		},
		{
			name:          "spaces and newlines",
			content:       "Hello \n world\t",
			expectedCount: float64(14),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			filePath := filepath.Join(dir, "test.txt")

			err := os.WriteFile(filePath, []byte(tt.content), 0644)
			if err != nil {
				t.Fatal(err)
			}

			reg := registry.New([]string{dir}, slog.Default())

			request := mcp.CallToolRequest{}
			request.Params.Arguments = map[string]interface{}{
				"path": filePath,
			}

			result, err := HandleGetFileInfo(context.Background(), reg, request)
			if err != nil {
				t.Fatal(err)
			}

			if result.IsError {
				t.Fatalf("tool returned error: %+v", result)
			}

			var response map[string]interface{}
			err = json.Unmarshal([]byte(result.Content[0].(mcp.TextContent).Text), &response)
			if err != nil {
				t.Fatal(err)
			}

			actual := response["characters"]
			if actual != tt.expectedCount {
				t.Errorf("characters = %v, want %v", actual, tt.expectedCount)
			}
		})
	}
}

func TestHandleGetFileInfoDirectoryHasNoCharacterCount(t *testing.T) {
	dir := t.TempDir()

	reg := registry.New([]string{dir}, slog.Default())

	request := mcp.CallToolRequest{}
	request.Params.Arguments = map[string]interface{}{
		"path": dir,
	}

	result, err := HandleGetFileInfo(context.Background(), reg, request)
	if err != nil {
		t.Fatal(err)
	}

	if result.IsError {
		t.Fatalf("tool returned error: %+v", result)
	}

	var response map[string]interface{}
	err = json.Unmarshal([]byte(result.Content[0].(mcp.TextContent).Text), &response)
	if err != nil {
		t.Fatal(err)
	}

	if _, exists := response["characters"]; exists {
		t.Error("directory should not have a characters field")
	}
}
