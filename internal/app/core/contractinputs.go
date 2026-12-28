package core

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

// inputsKey is the meta key of the contract files an analysis read, with their
// hashes. The digest of the sources leaves out large files, and a contract may
// be one.
const inputsKey = "contract_inputs"

// maxInputSize is as much of a contract file as can be read.
const maxInputSize = 10 << 20

// inputHash identifies the content of a file; "" when it cannot be read.
func inputHash(root *project.Root, rel string) string {
	f, err := root.Open(rel)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }() // read only
	sum := sha256.New()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return ""
	}
	if _, err := io.Copy(sum, io.LimitReader(f, maxInputSize+1)); err != nil {
		return ""
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// saveInputs records the contract files of an analysis.
func saveInputs(ctx context.Context, db *store.DB, inputs map[string]string) error {
	data, err := json.Marshal(inputs)
	if err != nil {
		return fmt.Errorf("save the contract files of the analysis: %w", err)
	}
	return setMeta(ctx, db, inputsKey, string(data), "")
}

// inputsUnchanged reports whether the contract files of the last analysis are
// as they were.
func inputsUnchanged(ctx context.Context, db *store.DB, root *project.Root) (bool, error) {
	stored, err := meta(ctx, db, inputsKey)
	if err != nil || stored == "" {
		return err == nil, err
	}
	var inputs map[string]string
	if err := json.Unmarshal([]byte(stored), &inputs); err != nil {
		return false, nil // written again by the next analysis
	}
	for file, hash := range inputs {
		if inputHash(root, file) != hash {
			return false, nil
		}
	}
	return true, nil
}
