package sdk

import (
	"os"

	"github.com/rs/zerolog"
)

var Logger *zerolog.Logger

func LoggerSetup() error {

	logger := zerolog.New(os.Stderr).With().Timestamp().Logger()

	Logger = &logger
	return nil
}

func GetLogger() *zerolog.Logger {
	return Logger
}
