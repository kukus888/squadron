package main

import (
	"flag"
	"kukus888/squadron/v2/models"
	"kukus888/squadron/v2/postgres"
	"log/slog"

	"gopkg.in/natefinch/lumberjack.v2"
)

var Configuration ApplicationConfiguration
var Storer models.Storer

func main() {
	configFile := flag.String("config", "configuration.yaml", "Path to the configuration file")

	appCfg, err := LoadAndParseConfiguration(*configFile)
	if err != nil {
		panic("Unable to load configuration: " + err.Error())
	} else {
		Configuration = *appCfg
	}

	// Init logging
	rotlog := &lumberjack.Logger{
		Filename:   Configuration.Logging.FilePath,
		MaxSize:    Configuration.Logging.MaxSize,
		MaxBackups: Configuration.Logging.MaxBackups,
		MaxAge:     Configuration.Logging.MaxAge,
		Compress:   Configuration.Logging.Compress,
	}
	log := slog.New(slog.NewJSONHandler(rotlog, &slog.HandlerOptions{
		Level: Configuration.Logging.SlogLevel,
	}))
	log.Info("Successfully initialised configuration and logging")

	// Connect to database
	Storer, err = postgres.NewPostgresDatabase(Configuration.Database.Dsn)
	if err != nil {
		panic(err.Error())
	}

	WebServer(&Configuration, rotlog)
}
