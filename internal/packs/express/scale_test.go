package express

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

// mesh is a project where every handler module imports and calls every other.
func mesh(modules int) map[string]string {
	files := map[string]string{"package.json": manifest4}
	var index strings.Builder
	index.WriteString("const express = require('express');\nconst app = express();\n")
	for i := range modules {
		var code strings.Builder
		code.WriteString("const { Router } = require('express');\nconst router = Router();\n")
		for j := range modules {
			if j != i {
				fmt.Fprintf(&code, "const m%d = require('./m%d');\n", j, j)
			}
		}
		code.WriteString("function work(input) {\n  if (!input) throw new Error('none');\n")
		for j := range modules {
			if j != i {
				fmt.Fprintf(&code, "  m%d.work(input);\n", j)
			}
		}
		code.WriteString("}\nrouter.get('/x', (req, res) => {\n  work(req.query.q);\n  res.json({});\n});\n")
		code.WriteString("module.exports = router;\nmodule.exports.work = work;\n")
		files[fmt.Sprintf("m%d.js", i)] = code.String()
		fmt.Fprintf(&index, "app.use('/m%d', require('./m%d'));\n", i, i)
	}
	files["index.js"] = index.String()
	return files
}

func TestAC_RD_7_DenseImportsFinish(t *testing.T) {
	dir := write(t, mesh(60))
	start := time.Now()
	out := analyse(t, dir)
	if took := time.Since(start); took > 60*time.Second {
		t.Errorf("analysis took %s", took)
	}
	if got := len(operations(out)); got != 60 {
		t.Errorf("%d operations", got)
	}
}

func TestAC_RD_1_LongCallChainsReportTheLimit(t *testing.T) {
	var code strings.Builder
	code.WriteString("const express = require('express');\nconst app = express();\n")
	const length = maxCallDepth + 4
	for i := range length {
		fmt.Fprintf(&code, "function f%d() { f%d(); }\n", i, i+1)
	}
	fmt.Fprintf(&code, "function f%d() {}\n", length)
	code.WriteString("app.get('/x', (req, res) => { f0(); res.json({}); });\n")
	out := analyse(t, write(t, map[string]string{"package.json": manifest4, "index.js": code.String()}))
	_, gaps := summary(out)
	if !slices.ContainsFunc(gaps, func(g string) bool { return strings.HasPrefix(g, "limit_reached ") }) {
		t.Errorf("a chain past the limit needs a gap: %v", gaps)
	}
}

func TestAC_RD_1_TwicePrefixedRoutersAndWrappers(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"package.json":    `{"dependencies":{"express":"4.22.3","typedi":"0.8.0","cors":"2.8.5"}}`,
		"server.js":       "const express = require('express');\nconst routes = require('./routes');\nconst h = require('./handlers');\nconst app = express();\napp.use(h.home);\napp.use('/api/v2', routes.api);\napp.use('/api', routes.api);\n",
		"routes/index.js": `module.exports = require("./routes");`,
		"routes/routes.js": `const { Router } = require('express');
const links = require('./links');
const api = Router();
api.use('/links', links);
module.exports = { api };
`,
		"routes/links.js": `const { Router } = require('express');
const cors = require('cors');
const h = require('../handlers');
const wrap = require('../wrap');
const router = Router();
router.post('/', cors(), h.view('x'), wrap(h.check), h.parse, wrap(h.create));
module.exports = router;
`,
		"wrap.js": `function wrap(fn) {
  return function wrapped(...args) {
    const next = args[args.length - 1];
    return Promise.resolve(fn(...args)).catch(next);
  };
}
module.exports = wrap;
`,
		"handlers.js": `const { Container } = require('typedi');
const Service = require('./service');
const view = (name) => (req, res, next) => { req.view = name; next(); };
async function check(req, res, next) {
  if (!req.user) return res.status(401).end();
  next();
}
function parse(req, res, next) { next(); }
function home(req, res, next) {
  if (req.path === '/') return res.redirect(302, '/home');
  next();
}
async function create(req, res) {
  const service = Container.get(Service);
  await service.create();
  res.status(201).end();
}
module.exports = { view, check, parse, create, home };
`,
		"service.js": "module.exports = class Service { create() { throw new Error('x'); } };\n",
	}))
	ids, gaps := summary(out)
	for _, want := range []string{
		"operation:POST /api/links", "operation:POST /api/v2/links", "outcome:POST /api/links:success:201",
		"outcome:POST /api/v2/links:unauthenticated:401",
	} {
		if !slices.Contains(ids, want) {
			t.Errorf("missing fact %s in %v", want, ids)
		}
	}
	if slices.Contains(ids, "outcome:POST /api/links:success:302") {
		t.Error("a redirect of a middleware is not a success of every route")
	}
	if !slices.Contains(gaps, "dynamic_dispatch Container.get") {
		t.Errorf("a service of a container needs a gap: %v", gaps)
	}
}
