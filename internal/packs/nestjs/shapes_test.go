package nestjs

import (
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

func TestAC_RD_1_BaseControllersQueryObjectsAndInferredResponses(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(`app.useGlobalPipes(new ValidationPipe());`),
		"src/app.module.ts": moduleFile(`import { RouterModule } from '@nestjs/core';
import { C } from './c.controller';
import { S } from './s.service';`, `C`, `S`),
		"src/dto.ts": `import { IsInt, IsOptional, Min } from 'class-validator';
import { PickType } from '@nestjs/swagger';
export class Filter { @IsOptional() @IsInt() @Min(1) page?: number; other?: string; }
export class Item { id: number; kind: 'a' | 'b'; }
export class Page<T> { items: T[]; }`,
		"src/s.service.ts": `import { Item } from './dto';
export class S { all(): Promise<Item[]> { return null; } }`,
		"src/base.ts": `import { Get, Query } from '@nestjs/common';
import { Filter, Page } from './dto';
export class Base<T> {
  @Get('page') page(@Query() filter: Filter): Page<T> { return null; }
}`,
		"src/c.controller.ts": `import { Controller, Get } from '@nestjs/common';
import { Base } from './base';
import { Item } from './dto';
import { S } from './s.service';
@Controller('c')
export class C extends Base<Item> {
  constructor(private readonly s: S) { super(); }
  @Get() all() { return this.s.all(); }
}`,
	})
	facts, gaps := summary(out)
	has(t, facts, "parameter:GET /c/page:query.page", "parameter:GET /c/page:query.other",
		"outcome:GET /c/page:invalid_input:400 framework_rule")
	var ids []string
	for _, f := range out.Facts {
		ids = append(ids, f.ID)
		if f.Kind == knowledge.KindResponseSchema && f.Operation == "GET /c" && f.Origin() != knowledge.OriginDerived {
			t.Error("an inferred response must be derived")
		}
	}
	has(t, ids, "schema_field:Page<Item>.items", "schema_field:Item.kind", "constraint:GET /c/page:query.page:min",
		"response_schema:GET /c:success")
	if len(gaps) != 0 {
		t.Errorf("gaps: %v", gaps)
	}
}

func TestAC_RD_1_ChangedValuesAreNotAssumed(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';
import { F } from './f';`, `C`, `{ provide: APP_FILTER, useClass: F }`),
		"src/f.ts": `import { Catch } from '@nestjs/common';
@Catch()
export class F {
  catch(e: any, host: any) {
    let status = 500;
    if (e) { status = e.getStatus(); }
    host.switchToHttp().getResponse().status(status).send();
  }
}`,
		"src/c.controller.ts": `import { Controller, Get, NotFoundException, UseInterceptors } from '@nestjs/common';
import { Wrap } from './wrap';
@Controller('c')
export class C {
  @Get() a() { throw new NotFoundException(); }
  @Get('b') @UseInterceptors(Wrap) b(): string { try { throw new NotFoundException(); } catch (e) { this.fail(e); } return ''; }
  fail(e) {}
}`,
		"src/wrap.ts": `export class Wrap { intercept(c, next) { return next.handle().pipe(map((data) => ({ data }))); } }`,
	})
	facts, gaps := summary(out)
	hasNo(t, facts, ":500")
	hasNo(t, facts, ":404")
	has(t, gaps, "unsupported_syntax F.catch", "unsupported_syntax C.b", "unsupported_syntax Wrap.intercept")
	if slices.ContainsFunc(out.Facts, func(f knowledge.Fact) bool { return f.ID == "response_schema:GET /c/b:success" }) {
		t.Error("a rewritten response has no schema")
	}
}

func TestAC_RD_1_RouterModuleAndTestCode(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": `import { Module } from '@nestjs/common';
import { RouterModule } from '@nestjs/core';
import { AdminModule } from './admin.module';
@Module({ imports: [AdminModule, RouterModule.register([{ path: 'admin', module: AdminModule }])] })
export class AppModule {}`,
		"src/admin.module.ts": `import { Module } from '@nestjs/common';
import { C } from './c.controller';
@Module({ controllers: [C] })
export class AdminModule {}`,
		"src/c.controller.ts": `import { Controller, Get } from '@nestjs/common';
@Controller('c')
export class C { @Get() a() {} }`,
		"src/c.controller.spec.ts": `import { Controller, Get } from '@nestjs/common';
@Controller('spec')
class S { @Get() a() {} }`,
		"src/lost.controller.ts": `import { Controller, Get } from '@nestjs/common';
@Controller('lost')
export class Lost { @Get() a() {} }`,
	})
	facts, gaps := summary(out)
	has(t, facts, "operation:GET /admin/c")
	hasNo(t, facts, "spec")
	hasNo(t, facts, "lost")
	has(t, gaps, "dynamic_dispatch Lost")
}
