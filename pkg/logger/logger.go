package logger

import (
	"log"

	"go.uber.org/zap"
)

var Log *zap.Logger

func InitLogger() {
	var err error
	
	// Create a production ready logger
	Log, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("can't initialize zap logger: %v", err)
	}

	// Make sure the global sugar logger is also replaced so others can use it conceptually if needed.
	zap.ReplaceGlobals(Log)
}

func Sync() {
	if Log != nil {
		_ = Log.Sync()
	}
}
