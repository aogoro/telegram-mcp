package tg

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInteractiveSessionPermissionsAndNoOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "session.json")
	if err := prepareInteractiveSession(path); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct {
		path string
		mode os.FileMode
	}{{path, 0600}, {filepath.Dir(path), 0700}} {
		info, err := os.Stat(item.path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != item.mode {
			t.Fatalf("permissions = %o", info.Mode().Perm())
		}
	}
	if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := prepareInteractiveSession(path); err == nil {
		t.Fatal("existing session must fail")
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "existing" {
		t.Fatal("session modified")
	}
}
