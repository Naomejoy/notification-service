package logger

import "go.uber.org/zap"

var Log *zap.Logger

func InitLogger(env string) {
	var err error
	if env == "production" {
		// Production JSON logger
		Log, err = zap.NewProduction()
	} else {
		// Development console-friendly logger
		Log, err = zap.NewDevelopment()
	}

	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}
	defer Log.Sync() // flushes buffer, if any
}
