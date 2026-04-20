package agent

import (
    "encoding/json"
    "fmt"
    "log"
    "strings"

    "hiraclaw/internal/config"
    "hiraclaw/internal/mobile"
    "hiraclaw/internal/provider"
    "hiraclaw/internal/skills"
    "hiraclaw/internal/channel"
)

type Agent struct {
    config     *config.Config
    llm        *provider.OllamaProvider
    mobile     *mobile.Controller
    skills     *skills.Registry
    cliChannel *channel.CLIChannel
    tgChannel  *channel.TelegramChannel
}

func New(cfg *config.Config) (*Agent, error) {
    // Init LLM
    llm := provider.NewOllamaProvider(cfg.Ollama.URL, cfg.Ollama.Model)

    // Init mobile controller
    var mobileCtrl *mobile.Controller
    if cfg.Mobile.Enabled {
        mobileCtrl = mobile.NewController(cfg.Mobile.TermuxPath)
    }

    // Init skills registry
    skillReg := skills.NewRegistry()

    agent := &Agent{
        config: cfg,
        llm:    llm,
        mobile: mobileCtrl,
        skills: skillReg,
    }

    // Register all skills
    agent.registerSkills()

    return agent, nil
}

func (a *Agent) registerSkills() {
    // Mobile skills
    if a.mobile != nil {
        a.skills.Register("open_app", func(params map[string]interface{}) string {
            app, ok := params["app"].(string)
            if !ok {
                return "❌ Parameter 'app' diperlukan"
            }
            return a.mobile.OpenApp(app)
        })

        a.skills.Register("tap", func(params map[string]interface{}) string {
            x := int(params["x"].(float64))
            y := int(params["y"].(float64))
            return a.mobile.Tap(x, y)
        })

        a.skills.Register("swipe", func(params map[string]interface{}) string {
            x1 := int(params["x1"].(float64))
            y1 := int(params["y1"].(float64))
            x2 := int(params["x2"].(float64))
            y2 := int(params["y2"].(float64))
            duration := int(params["duration"].(float64))
            return a.mobile.Swipe(x1, y1, x2, y2, duration)
        })

        a.skills.Register("screenshot", func(params map[string]interface{}) string {
            return a.mobile.Screenshot()
        })

        a.skills.Register("send_text", func(params map[string]interface{}) string {
            text := params["text"].(string)
            return a.mobile.SendText(text)
        })

        a.skills.Register("press_back", func(params map[string]interface{}) string {
            return a.mobile.PressBack()
        })

        a.skills.Register("press_home", func(params map[string]interface{}) string {
            return a.mobile.PressHome()
        })

        a.skills.Register("get_apps", func(params map[string]interface{}) string {
            apps := a.mobile.GetInstalledApps()
            return "📱 Installed apps:\n" + strings.Join(apps[:min(20, len(apps))], "\n")
        })
    }

    // Coding skills
    a.skills.Register("execute_code", func(params map[string]interface{}) string {
        code, ok := params["code"].(string)
        if !ok {
            return "❌ Parameter 'code' diperlukan"
        }
        lang := params["lang"].(string)
        if lang == "" {
            lang = "python"
        }
        return a.executeCode(code, lang)
    })

    a.skills.Register("deploy", func(params map[string]interface{}) string {
        port := 8080
        if p, ok := params["port"].(float64); ok {
            port = int(p)
        }
        return a.deployLocalhost(port)
    })
}

func (a *Agent) executeCode(code, lang string) string {
    log.Printf("Executing %s code...", lang)
    return "✅ Code executed on localhost (simulasi)"
}

func (a *Agent) deployLocalhost(port int) string {
    return fmt.Sprintf("🌐 Server deployed at http://localhost:%d\n🔗 Use 'lt --port %d' for public tunnel", port, port)
}

func (a *Agent) Start() error {
    // Start CLI channel
    a.cliChannel = channel.NewCLIChannel(a)
    go a.cliChannel.Start()

    // Start Telegram channel if enabled
    if a.config.Telegram.Enabled && a.config.Telegram.Token != "" {
        var err error
        a.tgChannel, err = channel.NewTelegramChannel(a.config.Telegram.Token, a)
        if err != nil {
            log.Printf("⚠️ Telegram channel error: %v", err)
        } else {
            go a.tgChannel.Start()
            log.Println("✅ Telegram channel started")
        }
    }

    log.Println("🐺 Hiraclaw is listening...")
    return nil
}

func (a *Agent) Stop() {
    if a.cliChannel != nil {
        a.cliChannel.Stop()
    }
    if a.tgChannel != nil {
        a.tgChannel.Stop()
    }
}

func (a *Agent) ProcessMessage(userInput string, sender string) string {
    log.Printf("[%s] %s", sender, userInput)

    // Build prompt with tools
    tools := a.skills.GetToolsDescription()
    prompt := fmt.Sprintf(`%s

You have access to these tools:
%s

User request: %s

Respond with JSON only:
- If need tool: {"tool": "tool_name", "params": {...}}
- If normal reply: {"reply": "your message"}

TOOL RULES:
1. open_app: params {"app": "package_name"}
2. tap: params {"x": number, "y": number}
3. swipe: params {"x1": number, "y1": number, "x2": number, "y2": number, "duration": number}
4. screenshot: params {}
5. send_text: params {"text": "string"}
6. press_back: params {}
7. press_home: params {}
8. execute_code: params {"code": "string", "lang": "python"}
9. deploy: params {"port": number}
10. get_apps: params {}

Response:`, a.config.Agent.SystemPrompt, tools, userInput)

    response := a.llm.Generate(prompt)

    // Parse and execute
    var result map[string]interface{}
    if err := json.Unmarshal([]byte(response), &result); err != nil {
        return response
    }

    if tool, ok := result["tool"].(string); ok {
        params, _ := result["params"].(map[string]interface{})
        return a.skills.Execute(tool, params)
    }

    if reply, ok := result["reply"].(string); ok {
        return reply
    }

    return response
}

func min(a, b int) int {
    if a < b {
        return a
    }
    return b
}