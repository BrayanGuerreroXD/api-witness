package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// serverCommand is one entry of an MCP configuration.
type serverCommand struct {
	Command string            `json:"command"`
	Args    []string          `json:"args"`
	Env     map[string]string `json:"env"`
}

// callServer starts the MCP server of a configuration and calls one of its
// tools. It writes the protocol by hand: only the fake agent needs it, and the
// product holds no MCP client.
func callServer(ctx context.Context, s serverCommand, tool string) error {
	timed, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(timed, s.Command, s.Args...)
	cmd.Env = os.Environ()
	for name, value := range s.Env {
		cmd.Env = append(cmd.Env, name+"="+value)
	}
	in, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("open the server input: %w", err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("open the server output: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the server: %w", err)
	}
	err = exchange(in, bufio.NewReader(out), tool)
	return errors.Join(err, in.Close(), cmd.Wait())
}

func exchange(in io.Writer, out *bufio.Reader, tool string) error {
	send := func(message map[string]any) error {
		message["jsonrpc"] = "2.0"
		return json.NewEncoder(in).Encode(message)
	}
	answer := func(id int) error {
		for {
			line, err := out.ReadBytes('\n')
			if err != nil {
				return fmt.Errorf("the server did not answer: %w", err)
			}
			var reply struct {
				ID    int             `json:"id"`
				Error json.RawMessage `json:"error"`
			}
			if json.Unmarshal(line, &reply) == nil && reply.ID == id {
				if reply.Error != nil {
					return fmt.Errorf("the server refused: %s", reply.Error)
				}
				return nil
			}
		}
	}
	if err := send(map[string]any{"id": 1, "method": "initialize", "params": map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "fake", "version": "1"},
	}}); err != nil {
		return err
	}
	if err := answer(1); err != nil {
		return err
	}
	if err := send(map[string]any{"method": "notifications/initialized"}); err != nil {
		return err
	}
	call := map[string]any{"name": tool, "arguments": map[string]any{}}
	if err := send(map[string]any{"id": 2, "method": "tools/call", "params": call}); err != nil {
		return err
	}
	return answer(2)
}
