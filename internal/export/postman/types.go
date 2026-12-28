package postman

// schemaURL identifies the Collection v2.1 format.
const schemaURL = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// Collection is the part of a Postman Collection v2.1 that is exported.
type Collection struct {
	Info Info   `json:"info"`
	Item []Item `json:"item"`
	Auth *Auth  `json:"auth,omitempty"`
}

// Info names a collection.
type Info struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Schema      string `json:"schema"`
}

// Item is one request of a collection with its scripts.
type Item struct {
	Name     string          `json:"name"`
	Event    []Event         `json:"event"`
	Request  Request         `json:"request"`
	Behavior map[string]bool `json:"protocolProfileBehavior,omitempty"`
}

// Event attaches a script to a request; Listen is "prerequest" or "test".
type Event struct {
	Listen string `json:"listen"`
	Script Script `json:"script"`
}

// Script is JavaScript, one entry per line.
type Script struct {
	Type string   `json:"type"`
	Exec []string `json:"exec"`
}

// Request is what Postman sends.
type Request struct {
	Method      string   `json:"method"`
	Header      []Header `json:"header"`
	URL         string   `json:"url"`
	Body        *Body    `json:"body,omitempty"`
	Auth        *Auth    `json:"auth,omitempty"`
	Description string   `json:"description,omitempty"`
}

// Header is one request header.
type Header struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Body is a raw JSON request body.
type Body struct {
	Mode    string         `json:"mode"`
	Raw     string         `json:"raw"`
	Options map[string]any `json:"options,omitempty"`
}

// Auth is a Postman authentication block. Only the field named by Type is set.
type Auth struct {
	Type   string      `json:"type"`
	Bearer []AuthField `json:"bearer,omitempty"`
	Basic  []AuthField `json:"basic,omitempty"`
	APIKey []AuthField `json:"apikey,omitempty"`
}

// AuthField is one setting of an authentication block.
type AuthField struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Type  string `json:"type"`
}

// Environment is a Postman environment file.
type Environment struct {
	Name   string     `json:"name"`
	Values []Variable `json:"values"`
	Scope  string     `json:"_postman_variable_scope"`
}

// Variable is one environment variable. Type is "default" or "secret".
type Variable struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}
