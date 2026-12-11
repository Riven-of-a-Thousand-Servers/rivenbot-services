package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"pgcr-processing-service/internal/utils"
)

const (
	xdgConfigDir         = ".config"
	configFileName       = "config.json"
	configDirName        = ".rivenbot"
	logFileName          = "rivenbot.log"
	EnvOverrideConfigDir = "RIVENBOT_CONFIG"
)

type Provider interface {
	Config() *Config
}

type Config struct {
	DataDir  string   `json:"dataDir"`
	Database Database `json:"db"`
	Logging  Logging  `json:"log"`
	Backfill Backfill `json:"backfill"`
}

type Logging struct {
	FileName string `json:"name"`
}

type Database struct {
	URL string `json:"url,omitempty"`
}

func Default() (*Config, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("unable to get the user's home directory")
	}

	return &Config{
		DataDir: filepath.Join(homeDir, ".config", "rivenbot"),
		Logging: Logging{FileName: "rivenbot.log"},
		Backfill: Backfill{
			TuiEnabled: true,
			DeadLetter: DeadLetter{Filename: "deadletter.jsonl"},
			Walker:     FileWalker{Filepattern: "*.zst"},
			Processor:  Processor{Workers: 1},
		},
	}, nil
}

func (c *Config) Defaults() {
	c.Logging.FileName = logFileName
	c.Database.URL = "postgres://localhost:5043/"

	c.Backfill.Walker.Filepattern = "*.zst"
	c.Backfill.Walker.MaxFiles = 0
	c.Backfill.Walker.MaxLines = 0
	c.Backfill.Walker.RootDir = "/Volumes/T7 Shield/"

	c.Backfill.Processor.Workers = 1
}

func candidatePaths() ([]string, error) {
	var paths []string

	if dir := os.Getenv(EnvOverrideConfigDir); dir != "" {
		paths = append(paths, filepath.Join(dir, configFileName))
	}

	if cwd, err := os.Getwd(); err == nil {
		paths = append(paths, filepath.Join(cwd, configDirName, configFileName))
	} else {
		return nil, fmt.Errorf("failed to get current working directory: %v", err)
	}

	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, configDirName, configFileName))
	} else {
		return nil, fmt.Errorf("failed to get user's home directory: %v", err)
	}

	if homeDir, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(homeDir, "rivenbot", configFileName))
	} else {
		return nil, fmt.Errorf("failed to fetch user config directory: %v", err)
	}

	return paths, nil
}

func Find() (string, error) {
	paths, err := candidatePaths()
	if err != nil {
		return "", err
	}

	for _, p := range paths {
		_, err := os.Stat(p)
		if err == nil {
			return p, nil
		}

		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("failed to check %s: %v", p, err)
		}
	}

	return "", nil
}

func Init() (*Config, error) {
	existing, err := Load()
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	cfg, err := Default()
	if err != nil {
		return nil, err
	}

	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(cwd, configDirName)
	if err := os.Mkdir(configDir, 0o755); err != nil {
		return nil, err
	}

	data, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')

	if err := utils.AtomicFileWrite(filepath.Join(configDir, configFileName), data, 0o644); err != nil {
		return nil, err
	}

	return cfg, nil
}

func Load() (*Config, error) {
	if existing, err := Find(); err != nil {
		return nil, err
	} else if existing != "" {
		return decodeConfig(existing)
	}

	return nil, nil
}

func decodeConfig(path string) (*Config, error) {
	var cfg Config
	r, err := os.Open(path)
	if err != nil {
		return &cfg, err
	}

	if err := json.NewDecoder(r).Decode(&cfg); err != nil {
		return &cfg, err
	}

	return &cfg, nil
}
