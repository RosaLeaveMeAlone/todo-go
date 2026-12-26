// Package notification delivers the messages the application sends to users.
package notification

import (
	"context"
	"log/slog"
)

// ConsoleNotifier prints what would have been emailed.
//
// DEVELOPMENT ONLY. It writes a password reset token to the log, and logs in a
// real deployment are shipped, indexed and kept: anybody who can read them
// could take over any account that asked for a reset. Swap this for a real
// mail adapter before deploying anywhere that matters.
type ConsoleNotifier struct {
	logger *slog.Logger
}

// NewConsoleNotifier creates a ConsoleNotifier.
func NewConsoleNotifier(logger *slog.Logger) *ConsoleNotifier {
	return &ConsoleNotifier{logger: logger}
}

// SendPasswordReset prints the token so it can be copied from the terminal.
func (n *ConsoleNotifier) SendPasswordReset(ctx context.Context, email, token string) error {
	n.logger.WarnContext(ctx, "password reset token issued (development notifier)",
		slog.String("email", email),
		slog.String("token", token),
	)

	return nil
}
