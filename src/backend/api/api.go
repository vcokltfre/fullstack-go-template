package api

import (
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/data"
	"github.com/vcokltfre/fullstack-go-template/src/backend/env"
	"github.com/vcokltfre/fullstack-go-template/src/frontend"
)

func Start(db *data.DB, sc *minio.Client) error {
	e := echo.New()

	e.HideBanner = true
	e.HidePort = true

	e.Use(frontend.Serve)
	e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			c.Set("db", db)
			c.Set("sc", sc)
			return next(c)
		}
	})

	logrus.Infof("Starting server on %s", env.Bind)

	return e.Start(env.Bind)
}
