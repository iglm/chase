package main

// `chase agent`: the CLI-agent door for multi-agent platforms.
// JSON Lines on stdin/stdout, one object per line, persistent
// multi-turn session, flushed after every reply so the platform
// can keep the process alive and talk turn by turn:
//
//	-> {"message":"hola","session":"plataforma-1"}
//	<- {"reply":"...","route":"cheap","input":10,"output":5,"session":"plataforma-1"}
//
// A plain-text line is accepted as a message too. Errors come
// back as {"error":"..."} and never kill the loop. Nothing but
// JSON goes to stdout; diagnostics stay on stderr.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/iglm/chase/internal/agent"
	"github.com/iglm/chase/internal/ramguard"
)

type agentIn struct {
	Message string `json:"message"`
	Content string `json:"content"`
	Session string `json:"session"`
	Strong  bool   `json:"strong"`
}

type agentOut struct {
	Reply   string `json:"reply,omitempty"`
	Route   string `json:"route,omitempty"`
	Input   int    `json:"input,omitempty"`
	Output  int    `json:"output,omitempty"`
	Session string `json:"session,omitempty"`
	Error   string `json:"error,omitempty"`
}

func runAgentJSONL(a *agent.Agent, strong bool, in io.Reader, out io.Writer) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 64*1024), int(ramguard.InputCapBytes(nil))) // techo declarado CHASE_MAX_INPUT_MIB
	enc := json.NewEncoder(out)
	flush := func() {
		if f, ok := out.(interface{ Flush() error }); ok {
			_ = f.Flush()
		}
	}
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		req := agentIn{Session: "cli:agent"}
		if strings.HasPrefix(line, "{") {
			if err := json.Unmarshal([]byte(line), &req); err != nil {
				_ = enc.Encode(agentOut{Error: "JSON inválido: " + err.Error()})
				flush()
				continue
			}
		} else {
			req.Message = line
		}
		msg := strings.TrimSpace(req.Message)
		if msg == "" {
			msg = strings.TrimSpace(req.Content)
		}
		session := strings.TrimSpace(req.Session)
		if session == "" {
			session = "cli:agent"
		}
		if !strings.Contains(session, ":") {
			session = "cli:" + session
		}
		if msg == "" {
			_ = enc.Encode(agentOut{Session: session, Error: "mensaje vacío: manda {\"message\":\"...\"}"})
			flush()
			continue
		}
		rep, err := a.CloneForParallelChat().AnswerInSession(session, msg, strong || req.Strong)
		if err != nil {
			_ = enc.Encode(agentOut{Session: session, Error: err.Error()})
			flush()
			continue
		}
		_ = enc.Encode(agentOut{
			Reply: rep.Text, Route: rep.Route,
			Input: rep.Input, Output: rep.Output, Session: session,
		})
		flush()
	}
	if err := sc.Err(); err != nil {
		if err == bufio.ErrTooLong {
			return fmt.Errorf("línea demasiado grande: techo de entrada declarado (CHASE_MAX_INPUT_MIB, defecto 16 MiB)")
		}
		return err
	}
	return nil
}
