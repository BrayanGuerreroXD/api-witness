package express

import (
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const manifest4 = `{"dependencies":{"express":"^4.19.0","zod":"3.23.0"}}`

// summary lists what an analysis found in short lines.
func summary(out knowledge.Extraction) (ids, gaps []string) {
	for _, f := range out.Facts {
		ids = append(ids, f.ID)
	}
	for _, g := range out.Gaps {
		gaps = append(gaps, string(g.Reason)+" "+g.Symbol)
	}
	return ids, gaps
}

func TestAC_RD_1_UnfamiliarShapes(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		facts []string // must be present
		none  []string // must be absent
		gaps  []string // must be present
	}{
		{
			name: "registering function, factory router and class controller",
			files: map[string]string{
				"package.json": manifest4,
				"app.ts": `import express from 'express';
import { register } from './health';
import { makeRouter } from './items';
const app = express();
register(app);
app.use('/v1', makeRouter());
export default app;
`,
				"health.ts": `import { Express } from 'express';
export function register(server: Express) {
  server.get('/health', (req, res) => res.send('ok'));
}
`,
				"items.ts": `import express from 'express';
import { ItemController } from './controller';
export function makeRouter() {
  const controller = new ItemController();
  const r = express.Router();
  r.get(['/items', '/things'], controller.list);
  r.get('/items/:id(\\d+)', controller.one.bind(controller));
  return r;
}
`,
				"controller.ts": `export class ItemController {
  list = async (req, res) => { res.status(200).json([]); };
  one(req, res) { return res.sendStatus(404); }
}
`,
			},
			facts: []string{
				"operation:GET /health", "operation:GET /v1/items", "operation:GET /v1/things",
				"operation:GET /v1/items/{id}", "outcome:GET /v1/items:success:200",
				"outcome:GET /v1/items/{id}:not_found:404", "parameter:GET /v1/items/{id}:path.id",
			},
		},
		{
			name: "async errors are lost in version 4 without a wrapper",
			files: map[string]string{
				"package.json": manifest4,
				"index.js": `const express = require('express');
const asyncHandler = require('express-async-handler');
const app = express();
class Gone extends Error { constructor() { super('gone'); this.status = 404; } }
app.get('/lost', async (req, res) => { throw new Gone(); });
app.get('/kept', asyncHandler(async (req, res) => { throw new Gone(); }));
app.get('/passed', async (req, res, next) => {
  try { throw new Gone(); } catch (e) { next(e); }
});
`,
			},
			facts: []string{"outcome:GET /kept:exception:Gone:404", "outcome:GET /passed:exception:Gone:404"},
			none:  []string{"outcome:GET /lost:exception:Gone:404"},
			gaps:  []string{"unsupported_syntax GET /lost"},
		},
		{
			name: "status an error handler computes, wildcard and loop",
			files: map[string]string{
				"package.json": manifest4,
				"index.js": `const express = require('express');
const app = express();
app.post('/a', (req, res, next) => next(new Error('x')));
load().forEach((p) => app.get('/' + p, (req, res) => res.end()));
app.get('/files/*', (req, res) => res.end());
app.use((err, req, res, next) => res.status(err.status).end());
`,
			},
			facts: []string{"operation:POST /a"},
			none:  []string{"operation:GET /files/*", "outcome:POST /a:success:200"},
			gaps:  []string{"dynamic_route app.get", "unsupported_syntax error handler"},
		},
		{
			name: "derived schemas and authentication",
			files: map[string]string{
				"package.json": manifest4,
				"index.js": `const express = require('express');
const { z } = require('zod');
const app = express();
const base = z.object({ name: z.string().min(3), age: z.number().int().max(9) });
const patch = base.pick({ name: true }).partial();
function requireAuth(req, res, next) {
  if (!req.headers.authorization) return res.sendStatus(401);
  next();
}
app.patch('/u', requireAuth, (req, res) => {
  const out = patch.safeParse(req.body);
  if (!out.success) return res.status(400).end();
  res.json(out.data);
});
`,
			},
			facts: []string{
				"auth:PATCH /u:requireAuth:unknown", "outcome:PATCH /u:unauthenticated:401",
				"outcome:PATCH /u:invalid_input:400", "schema_field:patch.name", "constraint:patch.name:min_length",
			},
			none: []string{"schema_field:patch.age", "parameter:PATCH /u:header.authorization"},
		},
		{
			name: "a project without routes says so",
			files: map[string]string{
				"package.json": manifest4,
				"index.js":     "const express = require('express');\nmodule.exports = express();\n",
			},
			gaps: []string{"unsupported_syntax express:"},
		},
		{
			name: "NestJS owns its application",
			files: map[string]string{
				"package.json": `{"dependencies":{"express":"5.0.0","@nestjs/core":"11.0.0"}}`,
				"main.ts":      "import express from 'express';\nconst app = express();\napp.get('/x', (q, s) => s.end());\n",
			},
			none: []string{"operation:GET /x"},
		},
		{
			name: "two applications are not mixed",
			files: map[string]string{
				"package.json": manifest4,
				"a.js": "const express = require('express');\nconst app = express();\n" +
					"app.get('/x', (req, res) => res.sendStatus(200));\n",
				"b.js": "const express = require('express');\nconst app = express();\n" +
					"app.get('/x', (req, res) => res.sendStatus(201));\n",
			},
			facts: []string{"outcome:GET /x:success:200"},
			none:  []string{"outcome:GET /x:success:201"},
			gaps:  []string{"unsupported_syntax GET /x"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids, gaps := summary(analyse(t, write(t, tt.files)))
			for _, want := range tt.facts {
				if !slices.Contains(ids, want) {
					t.Errorf("missing fact %s in %v", want, ids)
				}
			}
			for _, not := range tt.none {
				if slices.Contains(ids, not) {
					t.Errorf("unexpected fact %s", not)
				}
			}
			for _, want := range tt.gaps {
				if !slices.Contains(gaps, want) {
					t.Errorf("missing gap %q in %v", want, gaps)
				}
			}
		})
	}
}

func TestCapabilitiesAndRules(t *testing.T) {
	if len(Pack{}.Capabilities()) == 0 || len(Pack{}.Rules()) != 1 {
		t.Fatal("the pack states no capabilities or rules")
	}
}

func TestAC_RD_1_WrongFactsAreAvoided(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"package.json": manifest4,
		"index.js": `const express = require('express');
const app = express();
function created(req, res, next) { res.status(201); next(); }
app.post('/a', created, (req, res) => res.json({}));
app.use('/b', require('./missing'));
`,
	}))
	ids, gaps := summary(out)
	if slices.Contains(ids, "outcome:POST /a:success:200") {
		t.Error("a status set by a middleware must not become 200")
	}
	if !slices.Contains(gaps, "dynamic_route require('./missing')") {
		t.Errorf("an unreadable mount needs a gap: %v", gaps)
	}
}
