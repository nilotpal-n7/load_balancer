package config

import (
	"encoding/json"
	"os"
)

type SSLConfig struct {
    Enabled  bool   `json:"enabled"`
    Mode     string `json:"mode"`     // "manual" or "autocert"
    CertFile string `json:"certFile"` // For manual
    KeyFile  string `json:"keyFile"`  // For manual
    Domain   string `json:"domain"`   // For autocert
    CacheDir string `json:"cacheDir"` // For autocert
}

type Config struct {
    Listen    string   `json:"listen"`
    Protocol  string   `json:"protocol"`
    Algorithm string   `json:"algorithm"`
    Backends  []string `json:"backends"`
	SSL       SSLConfig  `json:"ssl"`
}

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	cfg := &Config{}
	err = decoder.Decode(cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}
