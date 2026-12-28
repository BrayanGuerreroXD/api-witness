package investigate

import (
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func TestLibraryExceptionsStateTheirStatus(t *testing.T) {
	tests := []struct {
		name, path, source, from, to, call, quote string
		status                                    int
		ok                                        bool
	}{
		{
			name: "class exception", path: "src/users.ts", from: "Users.create", to: "ConflictException", status: 409, ok: true,
			source: "import { ConflictException } from '@nestjs/common';\nexport class Users {\n  create(name: string) {\n    throw new ConflictException(name);\n  }\n}\n",
			quote:  "throw new ConflictException(name);",
		},
		{
			name: "same name from elsewhere", path: "src/users.ts", from: "Users.create", to: "ConflictException", status: 409,
			source: "import { ConflictException } from 'other';\nexport class Users {\n  create(name: string) {\n    throw new ConflictException(name);\n  }\n}\n",
			quote:  "throw new ConflictException(name);",
		},
		{
			name: "status constant", path: "app/users.py", from: "create", to: "HTTPException", status: 409, ok: true,
			source: "from fastapi import HTTPException, status\n\ndef create(name):\n    raise HTTPException(status_code=status.HTTP_409_CONFLICT)\n",
			quote:  "raise HTTPException(status_code=status.HTTP_409_CONFLICT)",
		},
		{
			name: "constant in a string", path: "app/users.py", from: "create", to: "HTTPException", status: 409,
			source: "from fastapi import HTTPException, status\n\ndef create(name):\n    raise HTTPException(400, 'status.HTTP_409_CONFLICT')\n",
			quote:  "raise HTTPException(400, 'status.HTTP_409_CONFLICT')",
		},
		{
			name: "caught in typescript", path: "src/users.ts", from: "Users.create", to: "ConflictException", status: 409,
			source: "import { ConflictException } from '@nestjs/common';\nexport class Users {\n  create(name: string) {\n    try {\n      throw new ConflictException(name);\n    } catch (e) {}\n  }\n}\n",
			quote:  "throw new ConflictException(name);",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ix := indexFiles(t, map[string]string{tt.path: tt.source}, reader.Options{})
			gap := knowledge.Gap{ID: "g", Operation: "POST /users", Symbol: tt.from}
			r := Check(Trace{
				GapID:      "g",
				Conclusion: Conclusion{Kind: "outcome", Operation: "POST /users", Condition: "conflict", Status: tt.status},
				Steps:      []Step{step(tt.from, RelThrows, tt.to, cite(t, ix, tt.path, tt.quote))},
			}, gap, ix)
			if r.Accepted != tt.ok {
				t.Fatalf("accepted=%v %+v", r.Accepted, r.Failures)
			}
		})
	}
}

func TestPythonAndTypeScriptCalls(t *testing.T) {
	tests := []struct {
		name, from, to, quote string
		files                 map[string]string
		ok                    bool
	}{
		{"injected member", "Api.create", "Users.add", "this.users.add(name);", map[string]string{
			"src/users.ts": "export class Users {\n  add(name: string) {}\n}\n",
			"src/api.ts": "import { Users } from './users';\nexport class Api {\n  constructor(private readonly users: Users) {}\n" +
				"  create(name: string) {\n    this.users.add(name);\n  }\n}\n",
		}, true},
		{"attribute set by init", "Api.create", "Users.add", "self.users.add(name)", map[string]string{
			"users.py": "class Users:\n    def add(self, name):\n        pass\n",
			"api.py": "from users import Users\n\nclass Api:\n    def __init__(self, users: Users):\n        self.users = users\n\n" +
				"    def create(self, name):\n        self.users.add(name)\n",
		}, true},
		{"untyped parameter", "create", "Users.add", "users.add(name)", map[string]string{
			"users.py": "class Users:\n    def add(self, name):\n        pass\n",
			"api.py":   "from users import Users\n\ndef create(users, name):\n    users.add(name)\n",
		}, false},
		{"module function", "create", "add", "users.add(name)", map[string]string{
			"users.py": "def add(name):\n    pass\n",
			"api.py":   "import users\n\ndef create(name):\n    users.add(name)\n",
		}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ix := indexFiles(t, tt.files, reader.Options{})
			path := "api.py"
			if _, ok := tt.files["src/api.ts"]; ok {
				path = "src/api.ts"
			}
			gap := knowledge.Gap{ID: "g", Operation: "POST /users", Symbol: tt.from}
			r := Check(Trace{
				GapID:      "g",
				Conclusion: Conclusion{Kind: "call", Operation: "POST /users", From: tt.from, To: tt.to},
				Steps:      []Step{step(tt.from, RelCalls, tt.to, cite(t, ix, path, tt.quote))},
			}, gap, ix)
			if r.Accepted != tt.ok {
				t.Fatalf("accepted=%v %+v", r.Accepted, r.Failures)
			}
		})
	}
}

func TestInjectsAndValidates(t *testing.T) {
	ix := ambiguous(t)
	validate := step("OrderController.create", RelValidates, "CreateOrderRequest",
		cite(t, ix, controller, "@Validated @RequestBody CreateOrderRequest request"))
	inject := step("OrderController.create", RelInjects, "OrderService",
		cite(t, ix, controller, "private final OrderService orderService;"))
	for _, tt := range []struct {
		step Step
		ok   bool
	}{
		{validate, true}, {inject, true},
		{step(inject.From, RelValidates, "OrderService", inject.Cite), false},
		{step(inject.From, RelInjects, "InventoryService", inject.Cite), false},
	} {
		c := &checker{p: newCodebase(ix)}
		l := &link{step: tt.step}
		var err error
		if l.from, err = c.p.lookup(tt.step.From); err != nil {
			t.Fatal(err)
		}
		if l.to, err = c.p.lookup(tt.step.To); err != nil {
			t.Fatal(err)
		}
		if !c.cite(l, 1) {
			t.Fatal(c.failures)
		}
		if err := c.p.verify(l, nil); (err == nil) != tt.ok {
			t.Errorf("%s %s to %s: %v", tt.step.From, tt.step.Relation, tt.step.To, err)
		}
	}
}
