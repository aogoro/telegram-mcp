package tg

import "testing"

func TestClientConstructionDoesNotAccessSession(t *testing.T) {
	client, err := New(1, "fake", "/does-not-exist/session.json").T()
	if err != nil || client == nil {
		t.Fatal("construction must not access the session or Telegram")
	}
}
