package main

import (
	"testing"

	"github.com/oficina-mecanica/web/internal/config"
)

func TestAllowed(t *testing.T) {
	if !allowed(config.Config{MongoDB: "x_dev"}) || allowed(config.Config{MongoDB: "prod"}) || allowed(config.Config{AppEnv: "production", MongoDB: "x_dev"}) {
		t.Fatal("unexpected seed guard")
	}
}
