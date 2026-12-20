package tg

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gotd/td/telegram/auth"
)

// AuthInteractive creates a new session and verifies the authenticated account.
func AuthInteractive(ctx context.Context, appID int, appHash, path string, input auth.UserAuthenticator) error {
	if err := prepareInteractiveSession(path); err != nil {
		return err
	}
	client, err := New(appID, appHash, path).T()
	if err != nil {
		return err
	}
	err = client.Run(ctx, func(ctx context.Context) error {
		if err := client.Auth().IfNecessary(ctx, auth.NewFlow(input, auth.SendCodeOptions{})); err != nil {
			return err
		}
		_, err := client.Self(ctx)
		return err
	})
	if err != nil {
		return fmt.Errorf("вход не завершён: проверьте номер, код, пароль, прокси и доступность Telegram; для повтора укажите новый путь сессии")
	}
	return nil
}

func prepareInteractiveSession(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return fmt.Errorf("не удалось создать каталог сессии")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return fmt.Errorf("нужен новый доступный путь сессии; существующая сессия не перезаписывается")
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("не удалось подготовить файл сессии")
	}
	return nil
}
