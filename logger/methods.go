package logger

import "tasks-api/internal/intlogger"

func NewLogger(path string) Logger {
	return intlogger.NewLogger(path)
}
