//    \\ SPIKE: Secure your secrets with SPIFFE. — https://spike.ist/
//  \\\\\ Copyright 2024-present SPIKE contributors.
// \\\\\\\ SPDX-License-Identifier: Apache-2.0

package cipher

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spiffe/spike-sdk-go/net"
)

func TestOpenInput_Stdin(t *testing.T) {
	in, cleanup, err := openInput("")

	if err != nil {
		t.Errorf("openInput(\"\") error = %v, want nil", err)
	}

	if in != os.Stdin {
		t.Error("openInput(\"\") should return os.Stdin")
	}

	if cleanup == nil {
		t.Error("openInput(\"\") should return a cleanup function")
	}

	// Cleanup should be safe to call (should not close stdin)
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("cleanup() error = %v, want nil", closeErr)
	}
}

func TestOpenInput_ValidFile(t *testing.T) {
	// Create a temporary file
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test-input.txt")
	content := []byte("test content for reading")

	if err := os.WriteFile(tempFile, content, 0600); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	in, cleanup, err := openInput(tempFile)

	if err != nil {
		t.Errorf("openInput(%q) error = %v, want nil", tempFile, err)
	}

	if in == nil {
		t.Fatal("openInput() should return a reader")
	}

	if cleanup == nil {
		t.Fatal("openInput() should return a cleanup function")
	}

	// Read content to verify it works
	data, readErr := io.ReadAll(in)
	if readErr != nil {
		t.Errorf("Failed to read from input: %v", readErr)
	}

	if string(data) != string(content) {
		t.Errorf("Read content = %q, want %q", string(data), string(content))
	}

	// Cleanup should close the file
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("cleanup() error = %v, want nil", closeErr)
	}
}

// TestOpenInput_FileAsRequestBody sends the input file the way the SDK's
// stream mode does. The HTTP client closes the request body before the server
// can see its end, so the cleanup must still own the file afterward.
func TestOpenInput_FileAsRequestBody(t *testing.T) {
	const content = "test content for posting"
	inFile := filepath.Join(t.TempDir(), "test-input.txt")
	if err := os.WriteFile(inFile, []byte(content), 0600); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	// Echo the body, reading it to the end before responding, as Nexus does.
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			body, readErr := io.ReadAll(r.Body)
			if readErr != nil {
				t.Errorf("Failed to read request body: %v", readErr)
			}
			if _, writeErr := w.Write(body); writeErr != nil {
				t.Errorf("Failed to write response: %v", writeErr)
			}
		}))
	defer server.Close()

	in, cleanup, openErr := openInput(inFile)
	if openErr != nil {
		t.Fatalf("openInput(%q) error = %v, want nil", inFile, openErr)
	}

	resp, postErr := net.StreamPost(
		context.Background(), server.Client(), server.URL, in,
	)
	if postErr != nil {
		t.Fatalf("StreamPost() error = %v, want nil", postErr)
	}
	got, readErr := io.ReadAll(resp)
	if readErr != nil {
		t.Errorf("Failed to read response: %v", readErr)
	}
	if closeErr := resp.Close(); closeErr != nil {
		t.Errorf("Failed to close response: %v", closeErr)
	}
	if string(got) != content {
		t.Errorf("Server received %q, want %q", got, content)
	}

	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("cleanup() error = %v, want nil", closeErr)
	}

	// The cleanup must release the file, not just report success.
	if _, err := in.Read(make([]byte, 1)); !errors.Is(err, os.ErrClosed) {
		t.Errorf("Read() after cleanup error = %v, want %v", err, os.ErrClosed)
	}
}

func TestOpenInput_NonexistentFile(t *testing.T) {
	in, _, err := openInput("/nonexistent/path/to/file.txt")

	if err == nil {
		t.Error("openInput() should return error for nonexistent file")
	}

	if in != nil {
		t.Error("openInput() should return nil reader on error")
	}

	// Verify error type
	if err != nil && err.Code != "fs_file_open_failed" {
		t.Errorf("Error code = %q, want %q", err.Code, "fs_file_open_failed")
	}
}

func TestOpenOutput_Stdout(t *testing.T) {
	out, cleanup, err := openOutput("")

	if err != nil {
		t.Errorf("openOutput(\"\") error = %v, want nil", err)
	}

	if out != os.Stdout {
		t.Error("openOutput(\"\") should return os.Stdout")
	}

	if cleanup == nil {
		t.Error("openOutput(\"\") should return a cleanup function")
	}

	// Cleanup should be safe to call (should not close stdout)
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("cleanup() error = %v, want nil", closeErr)
	}
}

func TestOpenOutput_ValidFile(t *testing.T) {
	// Create a temporary directory
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test-output.txt")

	out, cleanup, err := openOutput(tempFile)

	if err != nil {
		t.Errorf("openOutput(%q) error = %v, want nil", tempFile, err)
	}

	if out == nil {
		t.Fatal("openOutput() should return a writer")
	}

	if cleanup == nil {
		t.Fatal("openOutput() should return a cleanup function")
	}

	// Write content to verify it works
	testContent := "test output content"
	n, writeErr := out.Write([]byte(testContent))
	if writeErr != nil {
		t.Errorf("Failed to write to output: %v", writeErr)
	}
	if n != len(testContent) {
		t.Errorf("Wrote %d bytes, want %d", n, len(testContent))
	}

	// Cleanup should close the file
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("cleanup() error = %v, want nil", closeErr)
	}

	// Verify content was written
	data, readErr := os.ReadFile(filepath.Clean(tempFile))
	if readErr != nil {
		t.Errorf("Failed to read output file: %v", readErr)
	}

	if string(data) != testContent {
		t.Errorf("File content = %q, want %q", string(data), testContent)
	}
}

func TestOpenOutput_InvalidPath(t *testing.T) {
	// Try to create a file in a nonexistent directory
	out, _, err := openOutput("/nonexistent/directory/file.txt")

	if err == nil {
		t.Error("openOutput() should return error for invalid path")
	}

	if out != nil {
		t.Error("openOutput() should return nil writer on error")
	}

	// Verify error type
	if err != nil && err.Code != "fs_file_open_failed" {
		t.Errorf("Error code = %q, want %q", err.Code, "fs_file_open_failed")
	}
}

func TestOpenInput_CleanupIdempotent(t *testing.T) {
	// Create a temporary file
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test-cleanup.txt")

	if err := os.WriteFile(tempFile, []byte("test"), 0600); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	_, cleanup, err := openInput(tempFile)
	if err != nil {
		t.Fatalf("openInput() error = %v", err)
	}

	// The first call closes the file; later calls are no-ops.
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("first cleanup() error = %v, want nil", closeErr)
	}
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("second cleanup() error = %v, want nil", closeErr)
	}
}

func TestOpenOutput_CleanupIdempotent(t *testing.T) {
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test-cleanup-out.txt")

	_, cleanup, err := openOutput(tempFile)
	if err != nil {
		t.Fatalf("openOutput() error = %v", err)
	}

	// The first call closes the file; later calls are no-ops.
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("first cleanup() error = %v, want nil", closeErr)
	}
	if closeErr := cleanup(); closeErr != nil {
		t.Errorf("second cleanup() error = %v, want nil", closeErr)
	}
}

func TestOpenOutput_OverwritesExistingFile(t *testing.T) {
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "existing-file.txt")

	// Create a file with initial content
	initialContent := "initial content that should be overwritten"
	if err := os.WriteFile(tempFile, []byte(initialContent), 0600); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	out, cleanup, err := openOutput(tempFile)
	if err != nil {
		t.Fatalf("openOutput() error = %v", err)
	}

	// Write new content
	newContent := "new"
	if _, writeErr := out.Write([]byte(newContent)); writeErr != nil {
		t.Fatalf("Failed to write to output: %v", writeErr)
	}
	if closeErr := cleanup(); closeErr != nil {
		t.Fatalf("cleanup() error = %v", closeErr)
	}

	// Verify the file was overwritten (not appended)
	data, readErr := os.ReadFile(filepath.Clean(tempFile))
	if readErr != nil {
		t.Fatalf("Failed to read output file: %v", readErr)
	}
	if string(data) != newContent {
		t.Errorf("File content = %q, want %q (file should be overwritten)",
			string(data), newContent)
	}
}
