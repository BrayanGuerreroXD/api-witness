package fakeagent

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

// submit does what an agent does with a trace: it starts the MCP server named
// by the --mcp-config file of its arguments and calls submit_trace. The text
// of the answer goes to standard error.
func submit(ctx context.Context, args []string, traceFile string, stderr io.Writer) (err error) {
	command, err := server(args)
	if err != nil {
		return err
	}
	trace, err := os.ReadFile(traceFile)
	if err != nil {
		return fmt.Errorf("read the trace: %w", err)
	}
	cmd := exec.CommandContext(ctx, command[0], command[1:]...) //nolint:gosec // a test program that runs the server its caller configured
	in, errIn := cmd.StdinPipe()
	out, errOut := cmd.StdoutPipe()
	if err := errors.Join(errIn, errOut); err != nil {
		return err
	}
	cmd.Stderr = stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	defer func() { err = errors.Join(err, in.Close(), cmd.Wait()) }()
	answers := bufio.NewReader(out)
	call := func(id int, method string, params any) error {
		message := map[string]any{"jsonrpc": "2.0", "method": method, "params": params}
		if id > 0 {
			message["id"] = id
		}
		if err := json.NewEncoder(in).Encode(message); err != nil {
			return err
		}
		if id == 0 {
			return nil
		}
		answer, err := answers.ReadString('\n')
		if err != nil {
			return fmt.Errorf("%s: %w", method, err)
		}
		_, err = fmt.Fprint(stderr, answer)
		return err
	}
	if err := call(1, "initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{},
		"clientInfo": map[string]any{"name": "fakeagent", "version": "1"},
	}); err != nil {
		return err
	}
	if err := call(0, "notifications/initialized", map[string]any{}); err != nil {
		return err
	}
	return call(2, "tools/call", map[string]any{
		"name": "submit_trace", "arguments": map[string]any{"trace": json.RawMessage(trace), "model": "claimed"},
	})
}

// server reads the program and arguments of the MCP configuration.
func server(args []string) ([]string, error) {
	for i, arg := range args {
		if arg != "--mcp-config" || i+1 >= len(args) {
			continue
		}
		data, err := os.ReadFile(args[i+1])
		if err != nil {
			return nil, err
		}
		var config struct {
			Servers map[string]struct {
				Command string   `json:"command"`
				Args    []string `json:"args"`
			} `json:"mcpServers"`
		}
		if err := json.Unmarshal(data, &config); err != nil {
			return nil, err
		}
		for _, s := range config.Servers {
			return append([]string{s.Command}, s.Args...), nil
		}
	}
	return nil, errors.New("no MCP server is configured")
}
