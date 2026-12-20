package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuthFailureDoesNotLogSecrets(t *testing.T) {
	if os.Getenv("TELEGRAM_MCP_AUTH_HELPER") == "1" {
		os.Args = []string{"telegram-mcp", "--app-id", "1", "--api-hash", "private-api-hash", "--session", os.Getenv("TELEGRAM_MCP_INVALID_SESSION"), "auth", "--phone", "+123456789", "--password", "private-password"}
		main()
		return
	}
	block := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(block, []byte("fake"), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestAuthFailureDoesNotLogSecrets$")
	cmd.Env = []string{"TELEGRAM_MCP_AUTH_HELPER=1", "TELEGRAM_MCP_INVALID_SESSION=" + filepath.Join(block, "session.json"), "HOME=" + t.TempDir()}
	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatal("invalid session directory must fail")
	}
	for _, secret := range []string{"private-api-hash", "private-password", "+123456789"} {
		if strings.Contains(string(output), secret) {
			t.Fatal("auth output contains a secret")
		}
	}
	if !strings.Contains(string(output), "Telegram authentication failed") {
		t.Fatalf("unexpected failure: %s", output)
	}
}
