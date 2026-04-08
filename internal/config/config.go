package config

import (
	"time"

	"github.com/caarlos0/env"
)

type Config struct {
	Env           string        `env:"ENV" envDefault:"local"`
	HTTPAddr      string        `env:"HTTP_ADDR" envDefault:":8080"`
	ReadTimeout   time.Duration `env:"READ_TIMEOUT" envDefault:"5s"`
	WriteTimeout  time.Duration `env:"WRITE_TIMEOUT" envDefault:"30s"`
	IdleTimeout   time.Duration `env:"IDLE_TIMEOUT" envDefault:"60s"`

	// Gateway behavior
	MaxBodyBytes  int64         `env:"MAX_BODY_BYTES" envDefault:"10485760"` // 10MB
	UpstreamBase  string        `env:"UPSTREAM_BASE" envDefault:"http://localhost:9000"` // default upstream
	RequestIDHdr  string        `env:"REQUEST_ID_HEADER" envDefault:"X-Request-Id"`

	// Optional endpoints
	EnablePprof   bool          `env:"ENABLE_PPROF" envDefault:"false"`
	EnableMetrics bool          `env:"ENABLE_METRICS" envDefault:"true"`
}

func Load() (Config, error) {
	var c Config
	if err := env.Parse(&c); err != nil {
		return Config{}, err
	}
	return c, nil
}