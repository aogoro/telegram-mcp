package main

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/aogoro/telegram-mcp/internal/tg"
	"github.com/gotd/td/telegram/auth"
	telegramtg "github.com/gotd/td/tg"
	"github.com/urfave/cli/v3"
	"golang.org/x/term"
)

type terminalAuth struct{ read func(string) (string, error) }

func (a terminalAuth) Phone(context.Context) (string, error) {
	value, err := a.read("Номер телефона в международном формате (+...): ")
	if err != nil {
		return "", err
	}
	if !regexp.MustCompile(`^\+[1-9][0-9]{6,14}$`).MatchString(value) {
		return "", fmt.Errorf("некорректный формат номера")
	}
	return value, nil
}
func (a terminalAuth) Code(context.Context, *telegramtg.AuthSentCode) (string, error) {
	return a.read("Код Telegram (ввод скрыт): ")
}
func (a terminalAuth) Password(context.Context) (string, error) {
	return a.read("Пароль двухэтапной проверки (ввод скрыт): ")
}
func (terminalAuth) SignUp(context.Context) (auth.UserInfo, error) {
	return auth.UserInfo{}, fmt.Errorf("регистрация нового аккаунта не поддерживается")
}
func (terminalAuth) AcceptTermsOfService(context.Context, telegramtg.HelpTermsOfService) error {
	return fmt.Errorf("регистрация нового аккаунта не поддерживается")
}
func authInteractiveCommand(ctx context.Context, cmd *cli.Command) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
		return fmt.Errorf("для auth-interactive нужен интерактивный Терминал (TTY)")
	}
	if cmd.Args().Len() != 0 {
		return fmt.Errorf("auth-interactive не принимает аргументы")
	}
	input := terminalAuth{read: func(prompt string) (string, error) {
		fmt.Fprint(os.Stderr, prompt)
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("не удалось прочитать скрытый ввод")
		}
		result := strings.TrimSpace(string(value))
		for i := range value {
			value[i] = 0
		}
		return result, nil
	}}
	if err := tg.AuthInteractive(ctx, int(cmd.Root().Int("app-id")), cmd.Root().String("api-hash"), cmd.Root().String("session"), input); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Вход выполнен; аккаунт проверен, сессия сохранена.")
	return nil
}
