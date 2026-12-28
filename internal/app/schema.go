package app

import "github.com/BrayanGuerreroXD/api-witness/schemas"

// TraceSchema returns schemas/trace.v1.json, the shape of
// SubmitTraceRequest.Trace.
func TraceSchema() ([]byte, error) { return schemas.FS.ReadFile(schemas.TraceV1) }
