package reader

import (
	"slices"
	"testing"
)

type resolveCase struct{ from, name, want string } // want "" means unresolved

func checkResolve(t *testing.T, ix *Index, cases []resolveCase) {
	t.Helper()
	for _, c := range cases {
		s, ok := ix.Resolve(c.from, c.name)
		if s.Qualified != c.want || ok != (c.want != "") {
			t.Errorf("Resolve(%s, %s) = %q, %v; want %q", c.from, c.name, s.Qualified, ok, c.want)
		}
	}
}

func names(symbols []Symbol) []string {
	var out []string
	for _, s := range symbols {
		out = append(out, s.Qualified)
	}
	return out
}

func TestJavaSymbols(t *testing.T) {
	ix := build(t, map[string]string{
		"src/app/Api.java": `package app;
import lib.Repo;
import app.model.User;
import static app.Paths.USERS;
import app.other.*;
public class Api {
  private final Repo repo;
  private Service service;
  static final String BASE = "/api";
  enum Mode { FAST, SLOW }
  public User get() { return null; }
}
`,
		"src/app/Paths.java":        "package app;\nclass Paths { static final String USERS = \"/u\"; }\n",
		"src/app/Service.java":      "package app;\npublic interface Service { void run(); }\n",
		"src/app/Base.java":         "package app;\nabstract class Base implements Service {}\n",
		"src/app/One.java":          "package app;\nclass One extends Base {}\n",
		"src/app/impl/Two.java":     "package app.impl;\nimport app.Service;\nrecord Two(int n) implements Service {}\n",
		"src/app/model/User.java":   "package app.model;\npublic record User(String name, java.util.List<User> friends) {}\n",
		"src/app/other/Status.java": "package app.other;\npublic enum Status { ACTIVE }\n",
	})
	checkResolve(t, ix, []resolveCase{
		{"src/app/Api.java", "User", "app.model.User"},
		{"src/app/Api.java", "Service", "app.Service"},
		{"src/app/Api.java", "USERS", "app.Paths.USERS"},
		{"src/app/Api.java", "Paths.USERS", "app.Paths.USERS"},
		{"src/app/Api.java", "Status.ACTIVE", "app.other.Status.ACTIVE"},
		{"src/app/Api.java", "Mode.FAST", "app.Api.Mode.FAST"},
		{"src/app/Api.java", "BASE", "app.Api.BASE"},
		{"src/app/Api.java", "app.impl.Two", "app.impl.Two"},
		{"src/app/model/User.java", "java.util.List<User>", ""},
		{"src/app/Api.java", "Repo", ""},
	})
	if got := names(ix.Implementations("app.Service")); !slices.Equal(got, []string{"app.One", "app.impl.Two"}) {
		t.Errorf("implementations = %v", got)
	}
	for name, want := range map[string]struct {
		kind     SymbolKind
		typeName string
	}{
		"app.Api.service": {KindField, "Service"}, "app.Api.BASE": {KindConstant, "String"},
		"app.Api.get": {KindMethod, "User"}, "app.model.User.name": {KindField, "String"},
		"app.other.Status": {KindEnum, ""},
	} {
		if s, _ := ix.Symbol(name); s.Kind != want.kind || s.TypeName != want.typeName {
			t.Errorf("%s = %s %q", name, s.Kind, s.TypeName)
		}
	}
}

func TestPythonSymbols(t *testing.T) {
	ix := build(t, map[string]string{
		"svc/app/__init__.py":      "",
		"svc/app/models.py":        "from enum import Enum\nclass Role(str, Enum):\n    ADMIN = 'a'\nclass User:\n    name: str\n",
		"svc/app/deps/__init__.py": "from .auth import current_user\n",
		"svc/app/deps/auth.py":     "def current_user() -> str:\n    pass\n",
		"svc/app/routers/users.py": `from fastapi import APIRouter
from ..models import User as U
from .. import models
import app.models as m
import app.models
from app.deps import current_user
from app.services import *

router = APIRouter()
PREFIX = "/users"

class Admin(U):
    def __init__(self, repo: Repo):
        self.repo = repo

@router.get("/")
async def list_users() -> list:
    pass
`,
		"svc/app/services.py": "class Repo:\n    pass\n",
	})
	const from = "svc/app/routers/users.py"
	checkResolve(t, ix, []resolveCase{
		{from, "U", "svc.app.models.User"},
		{from, "models.Role.ADMIN", "svc.app.models.Role.ADMIN"},
		{from, "m.User", "svc.app.models.User"},
		{from, "app.models.User", "svc.app.models.User"},
		{from, "current_user", "svc.app.deps.auth.current_user"},
		{from, "Repo", "svc.app.services.Repo"},
		{from, "APIRouter", ""},
	})
	if got := names(ix.Implementations("svc.app.models.User")); !slices.Equal(got, []string{"svc.app.routers.users.Admin"}) {
		t.Errorf("implementations = %v", got)
	}
	for name, want := range map[string]struct {
		kind     SymbolKind
		typeName string
	}{
		"svc.app.routers.users.router":     {KindVariable, "APIRouter"},
		"svc.app.routers.users.PREFIX":     {KindConstant, ""},
		"svc.app.routers.users.Admin.repo": {KindField, "Repo"},
		"svc.app.routers.users.list_users": {KindFunction, "list"},
		"svc.app.models.Role":              {KindEnum, ""},
		"svc.app.models.User.name":         {KindField, "str"},
	} {
		if s, _ := ix.Symbol(name); s.Kind != want.kind || s.TypeName != want.typeName {
			t.Errorf("%s = %s %q", name, s.Kind, s.TypeName)
		}
	}
}

func TestEcmaSymbols(t *testing.T) {
	ix := build(t, map[string]string{
		"tsconfig.json": `{
  // comment
  "compilerOptions": { "baseUrl": ".", "paths": { "@app/*": ["src/*"], }, },
}`,
		"src/users/service.ts": "export default class UsersService implements Finder {}\nexport interface Finder { find(): void }\n",
		"src/dto/index.ts":     "export * from './user.dto';\nexport { Role as Kind } from './role';\n",
		"src/dto/user.dto.ts":  "export class UserDto { @IsEmail() email: string; }\n",
		"src/dto/role.ts":      "export enum Role { ADMIN = 'a' }\n",
		"src/users/controller.ts": `import Service, { Finder } from './service.js';
import { UserDto, Kind } from '@app/dto';
import * as dto from '../dto';
import { Get } from '@nestjs/common';

@Controller('users')
export class UsersController {
  constructor(private readonly users: Service) {}
  @Get() find(): Promise<UserDto> { return null; }
}
export const handler = async () => 1;
`,
		"js/routes.js": "const router = express.Router();\nmodule.exports = router;\n",
		"js/app.js":    "const users = require('./routes');\nconst { a: b } = require('./util');\n",
		"js/util.js":   "function c() {}\nexports.a = c;\n",
	})
	const from = "src/users/controller.ts"
	checkResolve(t, ix, []resolveCase{
		{from, "Service", "src/users/service#UsersService"},
		{from, "Finder", "src/users/service#Finder"},
		{from, "UserDto", "src/dto/user.dto#UserDto"},
		{from, "Kind.ADMIN", "src/dto/role#Role.ADMIN"},
		{from, "dto.UserDto", "src/dto/user.dto#UserDto"},
		{from, "Get", ""},
		{"js/app.js", "users", "js/routes#router"},
		{"js/app.js", "b", "js/util#c"},
	})
	if got := names(ix.Implementations("src/users/service#Finder")); !slices.Equal(got, []string{"src/users/service#UsersService"}) {
		t.Errorf("implementations = %v", got)
	}
	for name, want := range map[string]struct {
		kind     SymbolKind
		typeName string
	}{
		"src/users/controller#UsersController.users": {KindField, "Service"},
		"src/users/controller#UsersController.find":  {KindMethod, "Promise<UserDto>"},
		"src/users/controller#handler":               {KindFunction, ""},
		"src/dto/user.dto#UserDto.email":             {KindField, "string"},
		"js/routes#router":                           {KindConstant, "express.Router"},
	} {
		if s, _ := ix.Symbol(name); s.Kind != want.kind || s.TypeName != want.typeName {
			t.Errorf("%s = %s %q", name, s.Kind, s.TypeName)
		}
	}
}
