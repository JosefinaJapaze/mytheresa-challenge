package api

import "log/slog"

func LogInternalError(message string, err error) {
	slog.Error(message, "error", err)
}
