package knowledge

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// DecodeFact reads one fact from JSON. Unknown keys, such as "origin", are
// errors. It does not call Validate.
func DecodeFact(data []byte) (Fact, error) {
	var f Fact
	if err := decodeStrict(data, &f); err != nil {
		return Fact{}, fmt.Errorf("decode fact: %w", err)
	}
	return f, nil
}

// DecodeExtraction reads a facts document with the same strictness as
// DecodeFact.
func DecodeExtraction(data []byte) (Extraction, error) {
	var e Extraction
	if err := decodeStrict(data, &e); err != nil {
		return Extraction{}, fmt.Errorf("decode extraction: %w", err)
	}
	return e, nil
}

func decodeStrict(data []byte, into any) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected data after the value")
	}
	return nil
}
