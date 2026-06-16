package logger

import (
	"go.uber.org/zap"
)

// Log is the global logger instance.
var Log *zap.Logger

// Init initializes the global Zap logger with production configuration.
func Init() {
	var err error
	Log, err = zap.NewProduction()
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
}

// Sync flushes any buffered log entries.
func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
