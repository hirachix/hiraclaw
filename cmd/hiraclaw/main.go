package main

import (
    "fmt"
    "log"
    "os"
    "os/signal"
    "syscall"

    "hiraclaw/internal/agent"
    "hiraclaw/internal/config"
)

func main() {
    fmt.Println("\033[33m╔════════════════════════════════════╗\033[0m")
    fmt.Println("\033[33m║     🐺 HIRACLAW v1.0 READY 🐺     ║\033[0m")
    fmt.Println("\033[33m╚════════════════════════════════════╝\033[0m")
    fmt.Println()

    // Load config
    cfg, err := config.Load("config.yaml")
    if err != nil {
        log.Fatalf("❌ Gagal load config: %v", err)
    }

    // Create agent
    ag, err := agent.New(cfg)
    if err != nil {
        log.Fatalf("❌ Gagal init agent: %v", err)
    }

    // Start agent
    if err := ag.Start(); err != nil {
        log.Fatalf("❌ Agent error: %v", err)
    }

    // Wait for shutdown signal
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
    <-sigChan

    fmt.Println("\n👋 Hiraclaw shutdown...")
    ag.Stop()
}