package env

import (
	"os"

	"github.com/joho/godotenv"
)

var (
	Debug bool
)

func boolOrDefault(key string, or bool) bool {
	b, ok := os.LookupEnv(key)
	if !ok {
		return or
	}

	return b == "true" || b == "t" || b == "1" || b == "yes" || b == "y" || b == "on"
}

func Load() {
	godotenv.Load()

	Debug = boolOrDefault("DEBUG", false)
}
