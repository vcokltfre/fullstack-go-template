package storage

import (
	"github.com/minio/minio-go"
	"github.com/sirupsen/logrus"
	"github.com/vcokltfre/fullstack-go-template/src/backend/env"
)

func Connect() (*minio.Client, error) {
	var err error
	client, err := minio.New(env.MinioEndpoint, env.MinioAccessKey, env.MinioSecretKey, false)
	if err != nil {
		return nil, err
	}

	if _, err := client.ListBuckets(); err != nil {
		return nil, err
	}

	logrus.Infof("Connected to Minio at %s", env.MinioEndpoint)

	return client, nil
}
