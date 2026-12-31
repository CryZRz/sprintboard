package notification

import (
	"context"
	"log/slog"
)

type Notifier interface {
	Notify(ctx context.Context, userId string, message string) error
}

type LogNotifier struct {
	logger *slog.Logger
}

func NewLoggNotifier(logger *slog.Logger) *LogNotifier {
	return &LogNotifier{
		logger: logger,
	}
}

func (notifier *LogNotifier) Notify(ctx context.Context, userId string, message string) error {
	notifier.logger.InfoContext(
		ctx,
		"Notificacion eviada",
		slog.String("userid", userId),
		slog.String("message", message),
	)

	return nil
}

type NoOpNotifier struct{}

func (notifier *NoOpNotifier) Notify(ctx context.Context, userId string, message string) error {
	return nil
}
