package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// writeResources writes the go-winres description of one binary: the icon, the
// version information and the manifest.
func writeResources(path, version string, b binary) error {
	const icon = "icon.ico" // beside the description
	type object = map[string]any
	number, _, _ := strings.Cut(version, "-")
	number += ".0"
	// The icon is resource 3, which Wails loads for windows and dialogs, and
	// resource 32512, which it loads for the window class.
	icons := object{"#3": object{"0000": icon}}
	if b.tags != "" {
		icons["#32512"] = object{"0000": icon}
	}
	config := object{
		"RT_GROUP_ICON": icons,
		"RT_VERSION": object{"#1": object{"0000": object{
			"fixed": object{"file_version": number, "product_version": number},
			"info": object{"0409": object{
				"CompanyName":      "ApiWitness",
				"FileDescription":  b.description,
				"FileVersion":      version,
				"InternalName":     strings.TrimSuffix(b.file, ".exe"),
				"LegalCopyright":   "MIT License",
				"OriginalFilename": b.file,
				"ProductName":      "ApiWitness",
				"ProductVersion":   version,
			}},
		}}},
		"RT_MANIFEST": object{"#1": object{"0409": object{
			"identity":               object{"name": "ApiWitness", "version": number},
			"description":            b.description,
			"minimum-os":             "win10",
			"execution-level":        "as invoker",
			"dpi-awareness":          "per monitor v2",
			"long-path-aware":        true,
			"use-common-controls-v6": true,
		}}},
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return fmt.Errorf("encode resources: %w", err)
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("write resources: %w", err)
	}
	return nil
}
