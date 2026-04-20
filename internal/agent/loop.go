package agent

import (
    "time"
)

type ReActLoop struct {
    agent    *Agent
    maxSteps int
}

func NewReActLoop(agent *Agent, maxSteps int) *ReActLoop {
    return &ReActLoop{
        agent:    agent,
        maxSteps: maxSteps,
    }
}

func (l *ReActLoop) Run(input string) string {
    thought := input
    var finalAnswer string

    for i := 0; i < l.maxSteps; i++ {
        // Thought phase
        response := l.agent.ProcessMessage(thought, "loop")

        // Check if answer
        if len(response) < 200 && (response[:1] == "I" || response[:1] == "A") {
            finalAnswer = response
            break
        }

        thought = response
        time.Sleep(100 * time.Millisecond)
    }

    if finalAnswer == "" {
        finalAnswer = "Max steps reached without conclusion"
    }

    return finalAnswer
}