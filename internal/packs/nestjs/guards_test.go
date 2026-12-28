package nestjs

import (
	"slices"
	"strings"
	"testing"
)

const metadataGuards = `import { CanActivate, ExecutionContext, SetMetadata, applyDecorators } from '@nestjs/common';
import { Reflector } from '@nestjs/core';
export const Roles = (...roles: string[]) => SetMetadata('roles', roles);
export const Authenticated = (options = {}) => applyDecorators(SetMetadata('auth', options));
export const Public = () => SetMetadata('isPublic', true);
export class RolesGuard implements CanActivate {
  constructor(private reflector: Reflector) {}
  canActivate(context: ExecutionContext) {
    const roles = this.reflector.getAllAndOverride<string[]>('roles', [context.getHandler()]);
    if (!roles?.length) { return true; }
    return false;
  }
}
const readOptions = (reflector: Reflector, targets: any[]) => reflector.getAllAndOverride('auth', targets);
export class AuthGuard implements CanActivate {
  constructor(private reflector: Reflector) {}
  canActivate(context: ExecutionContext) {
    const options = readOptions(this.reflector, []);
    if (!options) { throw new Error('undeclared'); }
    if (options.public) { return true; }
    return false;
  }
}
export class TokenGuard implements CanActivate {
  constructor(private reflector: Reflector) {}
  canActivate(context: ExecutionContext) {
    const isPublic = this.reflector.get('isPublic', context.getHandler());
    if (isPublic) { return true; }
    return false;
  }
}`

func TestAC_RD_1_GuardsThatReadMetadata(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';
import { AuthGuard, TokenGuard } from './guards';`, `C`,
			`{ provide: APP_GUARD, useClass: AuthGuard }, { provide: APP_GUARD, useClass: TokenGuard }`),
		"src/guards.ts": metadataGuards,
		"src/c.controller.ts": `import { Controller, Get, UseGuards } from '@nestjs/common';
import { Authenticated, Public, Roles, RolesGuard } from './guards';
@Controller('c')
@UseGuards(RolesGuard)
export class C {
  @Get('plain') plain() {}
  @Get('admin') @Roles('admin') @Authenticated() admin() {}
  @Get('open') @Authenticated({ public: true }) open() {}
  @Get('free') @Public() @Authenticated() free() {}
}`,
	})
	facts, gaps := summary(out)
	var auth []string
	for _, f := range facts {
		if strings.HasPrefix(f, "auth:") {
			auth = append(auth, f)
		}
	}
	// AuthGuard does not read the key that @Public sets.
	want := []string{"auth:GET /c/admin:AuthGuard", "auth:GET /c/admin:RolesGuard", "auth:GET /c/free:AuthGuard"}
	if !slices.Equal(auth, want) {
		t.Errorf("auth facts: %v, want %v", auth, want)
	}
	has(t, gaps, "unsupported_syntax AuthGuard", "unsupported_syntax RolesGuard", "unsupported_syntax TokenGuard")
	if len(gaps) != 3 {
		t.Errorf("one gap for each guard: %v", gaps)
	}
}

func TestAC_RD_1_ExternalTypesAreGroupedByOrigin(t *testing.T) {
	out := readProject(t, map[string]string{
		"tsconfig.base.json": `{"compilerOptions":{"paths":{"@org/common/*":["./libs/common/*"]}}}`,
		"src/main.ts":        mainFile(``),
		"src/app.module.ts":  moduleFile(`import { C } from './c.controller';`, `C`, ``),
		"libs/common/index.ts": `import { Shape } from './shape';
export type { Shape };`,
		"libs/common/shape.ts": `export type Shape = { a: string };`,
		"src/c.controller.ts": `import { Controller, Get } from '@nestjs/common';
import { User, Order } from '@prisma/client';
import { Shape } from '@org/common/index';
@Controller('c')
export class C {
  @Get('u') u(): Promise<User> { return null; }
  @Get('o') o(): Promise<Order[]> { return null; }
  @Get('s') s(): Promise<Shape> { return null; }
}`,
	})
	_, gaps := summary(out)
	if !slices.Equal(gaps, []string{"external_type @prisma/client"}) || len(out.Gaps[0].Blocks) != 2 {
		t.Errorf("gaps: %+v", out.Gaps)
	}
}
