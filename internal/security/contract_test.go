package security_test

// contractWithSecrets returns a contract with secrets in every place that the
// comparison repeats: enum values, patterns, server and reference addresses.
func contractWithSecrets() (string, []string) {
	values := []string{
		fake("ghp_", "Zq9enum01Xv7abcdefghijklmnopqrstuvwx"),
		fake("Zq9server02", "Xv7"),
		fake("Zq9reference03", "Xv7"),
	}
	return `openapi: 3.0.3
info: {title: corpus, version: "1"}
servers:
  - url: "https://someone:` + values[1] + `@example.com/{version}"
paths:
  /corpus:
    get:
      parameters:
        - {name: key, in: query, schema: {type: string, enum: ["` + values[0] + `"]}}
        - {$ref: "http://someone:` + values[2] + `@example.com/p.yaml"}
      responses:
        "200": {description: ok}
`, values
}
