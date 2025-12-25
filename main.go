package main

import (
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/env"
)

func init() {
	env.Load()

	logrus.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})

	if env.Debug {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Debug("Debug mode is enabled")
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}
}

func main() {}
