package api

import (
	"github.com/labstack/echo/v4"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/env"
)

func Start() error {
	e := echo.New()

	e.HideBanner = true
	e.HidePort = true

	logrus.Infof("Starting server on %s", env.Bind)

	return e.Start(env.Bind)
}
