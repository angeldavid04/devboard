// Package notification defines notification delivery strategies.
package notification

import (
	"context"
	"log/slog"
)

// Notifier defines the contract for notification senders.
type Notifier interface {
	Notify(ctx context.Context, userID string, message string) error
}

// LogNotifier writes notifications to a structured logger.
type LogNotifier struct {
	logger *slog.Logger
}

// NewLogNotifier creates a LogNotifier with the given logger.
func NewLogNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

// Notify logs the notification and returns nil.
func (notifier *LogNotifier) Notify(ctx context.Context, userID string, message string) error {
	notifier.logger.InfoContext(ctx, "notificación enviada",
		slog.String("user_id", userID),
		slog.String("message", message),
	)

	return nil
}

// The strategy pattern makes notifiers easy to swap and test.

// NoOpNotifier implements Notifier for tests.
type NoOpNotifier struct{}

// Notify discards the notification and returns nil.
func (notifier *NoOpNotifier) Notify(_ context.Context, _ string, _ string) error {
	return nil
}
