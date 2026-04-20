package channel

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

type MessageHandler interface {
    ProcessMessage(input string, sender string) string
}

type CLIChannel struct {
    handler MessageHandler
    running bool
}

func NewCLIChannel(handler MessageHandler) *CLIChannel {
    return &CLIChannel{
        handler: handler,
        running: true,
    }
}

func (c *CLIChannel) Start() {
    scanner := bufio.NewScanner(os.Stdin)
    fmt.Println("\n🐺 Hiraclaw CLI Mode - Ketik 'exit' untuk keluar")
    fmt.Print("\n> ")

    for c.running && scanner.Scan() {
        input := strings.TrimSpace(scanner.Text())
        
        if input == "exit" || input == "quit" {
            break
        }
        
        if input == "" {
            fmt.Print("> ")
            continue
        }
        
        response := c.handler.ProcessMessage(input, "cli")
        fmt.Println(response)
        fmt.Print("\n> ")
    }
}

func (c *CLIChannel) Stop() {
    c.running = false
}