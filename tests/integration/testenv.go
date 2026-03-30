package integration

import (
	"os"
	"testing"
)

type Env struct {
	NATSURL  string
	MongoURI string
	MongoDB  string
}

func requireEnv(t *testing.T) Env {
	t.Helper()
	env := Env{
		NATSURL:  getenv("NATS_URL", "nats://127.0.0.1:4222"),
		MongoURI: os.Getenv("MONGO_URI"),
		MongoDB:  getenv("MONGO_DB", "sdk_learn_it"),
	}
	if env.MongoURI == "" {
		t.Skip("MONGO_URI not set; run docker compose -f deploy/docker-compose.yml up -d and set MONGO_URI")
	}
	return env
}

func getenv(k, fallback string) string {
	v := os.Getenv(k)
	if v == "" {
		return fallback
	}
	return v
}
