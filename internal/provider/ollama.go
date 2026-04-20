package provider

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "time"
)

type OllamaProvider struct {
    url   string
    model string
    client *http.Client
}

type GenerateRequest struct {
    Model   string `json:"model"`
    Prompt  string `json:"prompt"`
    Stream  bool   `json:"stream"`
}

type GenerateResponse struct {
    Response string `json:"response"`
}

func NewOllamaProvider(url, model string) *OllamaProvider {
    return &OllamaProvider{
        url:    url,
        model:  model,
        client: &http.Client{Timeout: 60 * time.Second},
    }
}

func (o *OllamaProvider) Generate(prompt string) string {
    reqBody := GenerateRequest{
        Model:   o.model,
        Prompt:  prompt,
        Stream:  false,
    }

    jsonData, err := json.Marshal(reqBody)
    if err != nil {
        return fmt.Sprintf("Error: %v", err)
    }

    resp, err := o.client.Post(o.url+"/api/generate", "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return fmt.Sprintf("❌ Ollama error: %v\nPastikan ollama serve jalan di %s", err, o.url)
    }
    defer resp.Body.Close()

    var result GenerateResponse
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return fmt.Sprintf("Error parsing response: %v", err)
    }

    return result.Response
}