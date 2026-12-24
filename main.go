package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/ikawaha/kagome-bot/client"
)

const (
	envSlackAppToken = "SLACK_APP_TOKEN"
	envSlackBotToken = "SLACK_BOT_TOKEN"
)

func resolveTokens(args []string, getenv func(string) string) (appToken, botToken string, err error) {
	switch len(args) {
	case 2:
		appToken, botToken = args[0], args[1]
	case 0:
		appToken, botToken = getenv(envSlackAppToken), getenv(envSlackBotToken)
	default:
		return "", "", errors.New("expected 2 positional arguments or none when using environment variables")
	}
	if appToken == "" || botToken == "" {
		return "", "", fmt.Errorf("both app-level token (%s) and bot token (%s) are required", envSlackAppToken, envSlackBotToken)
	}
	return appToken, botToken, nil
}

func main() {
	appToken, botToken, err := resolveTokens(os.Args[1:], os.Getenv)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "usage: %s [app-level-token slack-client-token]\n", os.Args[0])
		_, _ = fmt.Fprintf(os.Stderr, "       or set %s and %s environment variables\n", envSlackAppToken, envSlackBotToken)
		os.Exit(1)
	}
	var debug bool
	bot, err := client.New(appToken, botToken, debug)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("^C exits")
	if err = bot.Run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
