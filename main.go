package main

import (
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/api"
	"github.com/vcokltfre/fullstack-go-template/src/backend/data"
	"github.com/vcokltfre/fullstack-go-template/src/backend/data/storage"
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

func main() {
	db, err := data.Connect()
	if err != nil {
		logrus.Fatal(err)
	}
	defer db.Conn.Close()

	sc, err := storage.Connect()
	if err != nil {
		logrus.Fatal(err)
	}

	if err := api.Start(db, sc); err != nil {
		logrus.Fatal(err)
	}
}
