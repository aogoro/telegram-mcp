package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// A subprocess gives the real CLI closed stdin without changing the test runner's
// standard streams. No tools are called and the session contains only fake data.
func TestServeExitsOnEOF(t *testing.T) {
	if os.Getenv("TELEGRAM_MCP_EOF_HELPER") == "1" {
		os.Args = []string{"telegram-mcp", "--app-id", "1", "--api-hash", "fake", "--session", os.Getenv("TELEGRAM_MCP_FAKE_SESSION")}
		main()
		return
	}
	session := filepath.Join(t.TempDir(), "session.json")
	if err := os.WriteFile(session, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestServeExitsOnEOF$")
	cmd.Env = []string{"TELEGRAM_MCP_EOF_HELPER=1", "TELEGRAM_MCP_FAKE_SESSION=" + session, "HOME=" + t.TempDir()}
	output, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatalf("server hung after stdin EOF: %v", ctx.Err())
	}
	if err != nil {
		t.Fatalf("server failed: %v\n%s", err, output)
	}
}
