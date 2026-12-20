package tg

import (
	"fmt"
	"github.com/gotd/td/telegram"
)

type Client struct {
	appID       int
	appHash     string
	sessionPath string
}

func New(appID int, appHash, sessionPath string) *Client {
	return &Client{
		appID:       appID,
		appHash:     appHash,
		sessionPath: sessionPath,
	}
}

func (c *Client) T() (*telegram.Client, error) {
	opts := telegram.Options{
		SessionStorage: &telegram.FileSessionStorage{
			Path: c.sessionPath,
		},
		NoUpdates: true,
	}
	var err error
	opts, err = telegram.OptionsFromEnvironment(opts)
	if err != nil {
		return nil, fmt.Errorf("invalid Telegram environment configuration")
	}
	return telegram.NewClient(c.appID, c.appHash, opts), nil
}
