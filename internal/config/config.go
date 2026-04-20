package config

import (
    "os"

    "gopkg.in/yaml.v3"
)

type Config struct {
    Ollama   OllamaConfig   `yaml:"ollama"`
    Agent    AgentConfig    `yaml:"agent"`
    Mobile   MobileConfig   `yaml:"mobile"`
    Telegram TelegramConfig `yaml:"telegram"`
}

type OllamaConfig struct {
    URL   string `yaml:"url"`
    Model string `yaml:"model"`
}

type AgentConfig struct {
    Name          string `yaml:"name"`
    SystemPrompt  string `yaml:"system_prompt"`
    MaxIterations int    `yaml:"max_iterations"`
}

type MobileConfig struct {
    Enabled    bool   `yaml:"enabled"`
    TermuxPath string `yaml:"termux_path"`
}

type TelegramConfig struct {
    Enabled bool   `yaml:"enabled"`
    Token   string `yaml:"token"`
}

func Load(path string) (*Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }

    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, err
    }

    return &cfg, nil
}