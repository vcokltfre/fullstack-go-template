package env

import (
	"os"

	"github.com/joho/godotenv"
)

var (
	Debug          bool
	Bind           string
	DatabaseURL    string
	MinioEndpoint  string
	MinioAccessKey string
	MinioSecretKey string
)

func boolOrDefault(key string, or bool) bool {
	b, ok := os.LookupEnv(key)
	if !ok {
		return or
	}

	return b == "true" || b == "t" || b == "1" || b == "yes" || b == "y" || b == "on"
}

func stringOrDefault(key, or string) string {
	s, ok := os.LookupEnv(key)
	if !ok {
		return or
	}

	return s
}

func requiredString(key string) string {
	s, ok := os.LookupEnv(key)
	if !ok {
		panic("environment variable " + key + " is required but not set")
	}

	return s
}

func Load() {
	godotenv.Load()

	Debug = boolOrDefault("DEBUG", false)
	Bind = stringOrDefault("BIND", ":8080")
	DatabaseURL = stringOrDefault("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable")

	MinioEndpoint = requiredString("MINIO_ENDPOINT")
	MinioAccessKey = requiredString("MINIO_ACCESS_KEY")
	MinioSecretKey = requiredString("MINIO_SECRET_KEY")
}
