package skills

import (
    "fmt"
    "log"
    "sync"
)

type SkillFunc func(params map[string]interface{}) string

type Registry struct {
    mu     sync.RWMutex
    skills map[string]SkillFunc
}

func NewRegistry() *Registry {
    return &Registry{
        skills: make(map[string]SkillFunc),
    }
}

func (r *Registry) Register(name string, fn SkillFunc) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.skills[name] = fn
    log.Printf("✅ Skill registered: %s", name)
}

func (r *Registry) Execute(name string, params map[string]interface{}) string {
    r.mu.RLock()
    fn, exists := r.skills[name]
    r.mu.RUnlock()

    if !exists {
        return fmt.Sprintf("❌ Skill not found: %s", name)
    }

    return fn(params)
}

func (r *Registry) GetToolsDescription() string {
    r.mu.RLock()
    defer r.mu.RUnlock()

    desc := ""
    for name := range r.skills {
        desc += fmt.Sprintf("- %s\n", name)
    }
    return desc
}