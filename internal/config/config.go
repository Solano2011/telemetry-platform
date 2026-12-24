package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const (
	FaultNone  = "none"
	FaultSlow  = "slow"
	FaultFlaky = "flaky"
	FaultHang  = "hang"
)

const maxDeviceCount = 250

type Config struct {
	ListenAddr      string        `env:"EMU_LISTEN_ADDR" envDefault:":5020"`
	DeviceCount     int           `env:"EMU_DEVICE_COUNT" envDefault:"100"`
	FaultProfile    string        `env:"EMU_FAULT_PROFILE" envDefault:"none"`
	LogLevel        string        `env:"LOG_LEVEL" envDefault:"info"`
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("load .env file: %w", err)
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, fmt.Errorf("parse env config: %w", err)
	}

	if err := validate(cfg); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	return &cfg, nil
}

func validate(cfg Config) error {
	if cfg.DeviceCount <= 0 {
		return fmt.Errorf("EMU_DEVICE_COUNT must be positive, got %d", cfg.DeviceCount)
	}

	if cfg.ShutdownTimeout <= 0 {
		return fmt.Errorf("SHUTDOWN_TIMEOUT must be positive, got %s", cfg.ShutdownTimeout)
	}

	if cfg.DeviceCount > maxDeviceCount {
		return fmt.Errorf("EMU_DEVICE_COUNT must not exceed %d (Modbus unit id is one byte)", maxDeviceCount)
	}

	switch cfg.FaultProfile {
	case FaultNone, FaultSlow, FaultFlaky, FaultHang:
	default:
		return fmt.Errorf("unknown EMU_FAULT_PROFILE %q: want none|slow|flaky|hang", cfg.FaultProfile)
	}

	return nil
}
