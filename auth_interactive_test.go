package main

import (
	"context"
	"testing"

	"github.com/gotd/td/telegram/auth"
	"github.com/gotd/td/tg"
	"github.com/urfave/cli/v3"
)

type fakeAuthFlow struct {
	needPassword bool
	passwords    int
}

func (*fakeAuthFlow) SendCode(context.Context, string, auth.SendCodeOptions) (tg.AuthSentCodeClass, error) {
	return &tg.AuthSentCode{}, nil
}
func (f *fakeAuthFlow) SignIn(context.Context, string, string, string) (*tg.AuthAuthorization, error) {
	if f.needPassword {
		return nil, auth.ErrPasswordAuthNeeded
	}
	return &tg.AuthAuthorization{}, nil
}
func (f *fakeAuthFlow) Password(context.Context, string) (*tg.AuthAuthorization, error) {
	f.passwords++
	return &tg.AuthAuthorization{}, nil
}
func (*fakeAuthFlow) SignUp(context.Context, auth.SignUp) (*tg.AuthAuthorization, error) {
	panic("unexpected signup")
}
func TestInteractiveAuthPasswordOnlyWhenRequested(t *testing.T) {
	for _, need := range []bool{false, true} {
		calls := 0
		input := terminalAuth{read: func(string) (string, error) {
			calls++
			if calls == 1 {
				return "+123456789", nil
			}
			return "fake", nil
		}}
		client := &fakeAuthFlow{needPassword: need}
		if err := auth.NewFlow(input, auth.SendCodeOptions{}).Run(context.Background(), client); err != nil {
			t.Fatal(err)
		}
		expected := 2
		if need {
			expected = 3
		}
		if calls != expected {
			t.Fatalf("read calls = %d, want %d", calls, expected)
		}
	}
}
func TestInteractiveAuthRejectsNonTTY(t *testing.T) {
	if err := authInteractiveCommand(context.Background(), &cli.Command{}); err == nil {
		t.Fatal("expected TTY error")
	}
}
