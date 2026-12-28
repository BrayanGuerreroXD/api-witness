package express

import (
	"slices"
	"testing"
)

// The shapes below are common in real projects; the code is written here.
func TestAC_RD_1_RouteTablesAndRegisteringModules(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"package.json":  `{"dependencies":{"express":"4.19.0","celebrate":"15.0.0"}}`,
		"tsconfig.json": `{ "compilerOptions": { "baseUrl": ".", "paths": { "@/*": ["./src/*"] } } }`,
		"src/app.ts": `import express from 'express';
import load from './load';
const app = express();
load({ server: app });
`,
		"src/load.ts": `import routes from '@/api';
import config from '@/config';
export default ({ server }: { server: any }) => {
  server.use(config.prefix, routes());
  server.use((err, req, res, next) => res.status(err.status || 500).end());
};
`,
		"src/config.ts": `export default { prefix: '/api' };`,
		"src/api/index.ts": `import { Router } from 'express';
import things from './things';
export default () => {
  const router = Router();
  things(router);
  const table = [{ path: '/a', route: require('./a') }];
  table.forEach((entry) => router.use(entry.path, entry.route));
  for (const [path, route] of [['/b', require('./a')]]) { router.use(path, route); }
  if (process.env.DEV) {
    [{ path: '/dev', route: require('./dev') }].forEach((e) => router.use(e.path, e.route));
  }
  return router;
};
`,
		"src/api/things.ts": `import { Router } from 'express';
import { celebrate, Joi } from 'celebrate';
const route = Router();
export default (app: Router) => {
  app.use('/things', route);
  route.post('/', celebrate({ body: Joi.object({ name: Joi.string().required() }) }),
    (req, res) => res.status(201).end());
};
`,
		"src/api/a.js":   "const r = require('express').Router();\nr.get('/x', (req, res) => res.end());\nmodule.exports = r;\n",
		"src/api/dev.js": "const r = require('express').Router();\nr.get('/y', (req, res) => res.end());\nmodule.exports = r;\n",
	}))
	ids, gaps := summary(out)
	for _, want := range []string{
		"operation:POST /api/things", "operation:GET /api/a/x", "operation:GET /api/b/x",
		"outcome:POST /api/things:invalid_input:500", "schema_field:post_api_things_body.name",
	} {
		if !slices.Contains(ids, want) {
			t.Errorf("missing fact %s in %v", want, ids)
		}
	}
	if slices.Contains(ids, "operation:GET /api/dev/y") {
		t.Error("a route mounted under a condition in a loop must not be listed")
	}
	if !slices.Contains(gaps, "dynamic_route router.use") {
		t.Errorf("the conditional loop needs a gap: %v", gaps)
	}
}

func TestAC_RD_1_ValidationObjectsAndErrorClasses(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"package.json": `{"dependencies":{"express":"4.19.0","joi":"17.0.0","http-status":"1.0.0"}}`,
		"index.js": `const express = require('express');
const status = require('http-status');
const Joi = require('joi');
const passport = require('passport');
const { pick } = require('./pick');
class ApiError extends Error {
  constructor(code, message) { super(message); this.statusCode = code; }
}
const rules = { create: { body: Joi.object().keys({ name: Joi.string().required() }) } };
const validate = (schema) => (req, res, next) => {
  const wanted = pick(schema, ['body']);
  const { error } = Joi.compile(wanted).validate(req);
  if (error) return next(new ApiError(status.BAD_REQUEST, 'bad'));
  return next();
};
const auth = (...rights) => (req, res, next) => {
  if (rights.length) return next(new ApiError(status.FORBIDDEN, 'no'));
  return next();
};
const catchAsync = (fn) => (req, res, next) => { Promise.resolve(fn(req, res, next)).catch((err) => next(err)); };
const app = express();
app.use(passport.initialize());
app.post('/a', auth(), validate(rules.create), catchAsync(async (req, res) => {
  throw new ApiError(status.NOT_FOUND, 'gone');
}));
app.use((err, req, res, next) => {
  const { statusCode } = err;
  res.status(statusCode).send({});
});
`,
		"pick.js": "const pick = (o, keys) => keys.reduce((out, k) => out, {});\nmodule.exports = { pick };\n",
	}))
	ids, _ := summary(out)
	for _, want := range []string{
		"outcome:POST /a:invalid_input:400", "outcome:POST /a:exception:ApiError:404",
		"parameter:POST /a:body", "schema_field:create.body.name",
	} {
		if !slices.Contains(ids, want) {
			t.Errorf("missing fact %s in %v", want, ids)
		}
	}
	for _, not := range []string{"outcome:POST /a:exception:ApiError:403", "auth:POST /a:passport:unknown"} {
		if slices.Contains(ids, not) {
			t.Errorf("unexpected fact %s", not)
		}
	}
}
