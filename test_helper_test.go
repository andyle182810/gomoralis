package gomoralis_test

import (
	"log/slog"
	"os"
	"testing"

	"github.com/andyle182810/gomoralis"
)

func newTestClient(t *testing.T) *gomoralis.Client {
	t.Helper()

	apiKey := os.Getenv("MORALIS_API_KEY")
	if apiKey == "" {
		t.Skip("MORALIS_API_KEY environment variable not set")
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource:   false,
		Level:       slog.LevelDebug,
		ReplaceAttr: nil,
	}))

	opts := []gomoralis.Option{
		gomoralis.WithDebug(true),
		gomoralis.WithLogger(logger),
	}

	if host := os.Getenv("MORALIS_HOST"); host != "" {
		opts = append(opts, gomoralis.WithBaseURL(host))
	}

	client, err := gomoralis.NewClient(apiKey, opts...)
	if err != nil {
		t.Fatalf("failed to create client: %v", err)
	}

	return client
}
