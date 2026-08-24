package logger

import "context"

type NoOpLogger struct{}

func (n *NoOpLogger) Warning(message string, args ...any)                             {}
func (n *NoOpLogger) Info(message string, args ...any)                                {}
func (n *NoOpLogger) Debug(message string, args ...any)                               {}
func (n *NoOpLogger) Error(message string, args ...any)                               {}
func (n *NoOpLogger) Log(ctx context.Context, level int, message string, args ...any) {}
