package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
)

type exceptionFile struct {
	Exceptions []struct {
		Name   string `json:"name"`
		Reason string `json:"reason"`
	} `json:"exceptions"`
}

// loadExceptions returns the reason for each excepted dependency. A missing
// file means no exceptions; an entry without a name or a reason is an error.
func loadExceptions(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read exceptions: %w", err)
	}
	var file exceptionFile
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	reasons := make(map[string]string, len(file.Exceptions))
	for i, e := range file.Exceptions {
		if strings.TrimSpace(e.Name) == "" || strings.TrimSpace(e.Reason) == "" {
			return nil, fmt.Errorf("%s: entry %d needs a name and a reason", path, i+1)
		}
		reasons[e.Name] = e.Reason
	}
	return reasons, nil
}
