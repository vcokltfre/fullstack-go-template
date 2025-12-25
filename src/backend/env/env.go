package env

import (
	"os"

	"github.com/joho/godotenv"
)

var (
	Debug bool
	Bind  string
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

func Load() {
	godotenv.Load()

	Debug = boolOrDefault("DEBUG", false)
	Bind = stringOrDefault("BIND", ":8080")
}
