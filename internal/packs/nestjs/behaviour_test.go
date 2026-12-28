package nestjs

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const manifest = `{"dependencies":{"@nestjs/core":"^11.0.0","@nestjs/common":"^11.0.0"}}`

// readProject writes a small application and reads it.
func readProject(t *testing.T, files map[string]string) knowledge.Extraction {
	t.Helper()
	dir := t.TempDir()
	if _, ok := files["package.json"]; !ok {
		files["package.json"] = manifest
	}
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return analyse(t, dir)
}

func mainFile(settings string) string {
	return `import { NestFactory } from '@nestjs/core';
import { RequestMethod, ValidationPipe, VersioningType } from '@nestjs/common';
import { AppModule } from './app.module';
async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  ` + settings + `
  await app.listen(3000);
}
bootstrap();`
}

func moduleFile(imports, controllers, providers string) string {
	return `import { Module } from '@nestjs/common';
import { APP_GUARD, APP_PIPE, APP_FILTER } from '@nestjs/core';
` + imports + `
@Module({ controllers: [` + controllers + `], providers: [` + providers + `] })
export class AppModule {}`
}

// summary lists operations, outcomes, guards and gaps.
func summary(out knowledge.Extraction) (facts, gaps []string) {
	for _, f := range out.Facts {
		switch f.Kind {
		case knowledge.KindOperation, knowledge.KindAuth, knowledge.KindCall, knowledge.KindParameter:
			facts = append(facts, f.ID)
		case knowledge.KindOutcome:
			facts = append(facts, f.ID+" "+string(f.Origin()))
		}
	}
	for _, g := range out.Gaps {
		gaps = append(gaps, string(g.Reason)+" "+g.Symbol)
	}
	slices.Sort(facts)
	slices.Sort(gaps)
	return facts, gaps
}

func has(t *testing.T, list []string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !slices.Contains(list, w) {
			t.Errorf("missing %q in\n%s", w, strings.Join(list, "\n"))
		}
	}
}

func hasNo(t *testing.T, list []string, part string) {
	t.Helper()
	for _, l := range list {
		if strings.Contains(l, part) {
			t.Errorf("unexpected %q", l)
		}
	}
}

func TestAC_RD_1_ExclusionsPipesAndDefaults(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(`app.setGlobalPrefix('api', { exclude: ['health', '.well-known{/*wildcard}', { path: 'docs/(.*)', method: RequestMethod.GET }] });
  app.enableVersioning({ type: VersioningType.URI, defaultVersion: '1' });`),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';`, `C`, ``),
		"src/c.controller.ts": `import { All, Controller, Get, Param, ParseIntPipe, Query, HttpStatus, VERSION_NEUTRAL, Version } from '@nestjs/common';
@Controller()
export class C {
  @Version(VERSION_NEUTRAL) @Get('health') health() {}
  @Get(['a', 'b']) two() {}
  @Version(VERSION_NEUTRAL) @Get('.well-known/x') known() {}
  @All('any') any() {}
  @Get('n/:id') one(@Param('id', ParseIntPipe) id: number, @Query('q', new ParseIntPipe({ errorHttpStatusCode: HttpStatus.NOT_ACCEPTABLE, optional: true })) q?: number) {}
}`,
	})
	facts, gaps := summary(out)
	has(t, facts, "operation:GET /health", "operation:GET /.well-known/x", "operation:GET /api/v1/a", "operation:GET /api/v1/b",
		"outcome:POST /api/v1/any:success:200 framework_rule",
		"outcome:GET /api/v1/n/{id}:invalid_input:400 framework_rule",
		"outcome:GET /api/v1/n/{id}:invalid_input:406 derived")
	if len(gaps) != 0 {
		t.Errorf("gaps: %v", gaps)
	}
}

func TestAC_RD_1_ProvidersFiltersAndGlobalGuards(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';
import { ValidationPipe } from '@nestjs/common';
import { AuthGuard } from './auth.guard';
import { All } from './all.filter';
import { Impl } from './impl';`, `C`,
			`{ provide: APP_PIPE, useClass: ValidationPipe }, { provide: APP_GUARD, useClass: AuthGuard },
			{ provide: APP_FILTER, useClass: All }, { provide: 'STORE', useClass: Impl }`),
		"src/auth.guard.ts": `export class AuthGuard { constructor(private reflector: any) {} canActivate() { return true; } }`,
		"src/public.ts": `import { SetMetadata } from '@nestjs/common';
export const Public = () => SetMetadata('isPublic', true);`,
		"src/all.filter.ts": `import { Catch, ExceptionFilter, HttpException } from '@nestjs/common';
@Catch()
export class All implements ExceptionFilter {
  catch(e: unknown, host: any) {
    const status = e instanceof HttpException ? e.getStatus() : 500;
    host.switchToHttp().getResponse().status(status).json({});
  }
}`,
		"src/store.ts": `export interface Store { save(): void }`,
		"src/impl.ts": `import { GoneException } from '@nestjs/common';
export class Impl { save() { throw new GoneException(); } }`,
		"src/dto.ts": `import { IsString } from 'class-validator';
export class Dto { @IsString() name: string; }`,
		"src/c.controller.ts": `import { Body, Controller, Get, Inject, Post, NotFoundException, ForbiddenException } from '@nestjs/common';
import { Store } from './store';
import { Dto } from './dto';
import { Public } from './public';
@Controller('c')
export class C {
  constructor(@Inject('STORE') private readonly store: Store) {}
  @Post() create(@Body() body: Dto) { this.store.save(); }
  @Public() @Get() open() {
    try { throw new NotFoundException(); } catch (e) { console.log(e); }
    try { this.store.save(); } catch { throw new ForbiddenException(); }
  }
}`,
	})
	facts, gaps := summary(out)
	has(t, facts, "call:C.create:Impl.save",
		"outcome:POST /c:invalid_input:400 framework_rule",
		"outcome:POST /c:exception:GoneException:410 derived",
		"outcome:GET /c:forbidden:403 declared")
	hasNo(t, facts, "auth:")
	hasNo(t, facts, "404")
	hasNo(t, facts, "GET /c:exception:GoneException")
	has(t, gaps, "unsupported_syntax AuthGuard")
}

func TestAC_RD_8_TwoImplementationsAreAGap(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts":       mainFile(``),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';`, `C`, ``),
		"src/store.ts":      `export abstract class Store { abstract save(): void }`,
		"src/impls.ts": `import { Store } from './store';
export class A extends Store { save() {} }
export class B extends Store { save() {} }`,
		"src/c.controller.ts": `import { Controller, Post } from '@nestjs/common';
import { Store } from './store';
@Controller('c')
export class C {
  constructor(private readonly store: Store) {}
  @Post() create() { this.store.save(); }
}`,
	})
	facts, gaps := summary(out)
	hasNo(t, facts, "call:")
	has(t, gaps, "multiple_implementations Store.save")
}

func TestAC_RD_1_UnknownValuesAreGapsNotFacts(t *testing.T) {
	cases := map[string]struct{ settings, gap string }{
		"prefix":  {`app.setGlobalPrefix(process.env.PREFIX);`, "dynamic_route PREFIX"},
		"version": {`app.enableVersioning(options());`, "dynamic_route enableVersioning"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			out := readProject(t, map[string]string{
				"src/main.ts":       mainFile(c.settings),
				"src/app.module.ts": moduleFile(`import { C } from './c.controller';`, `C`, ``),
				"src/c.controller.ts": `import { Controller, Get } from '@nestjs/common';
@Controller('c')
export class C { @Get() a() {} }`,
			})
			facts, gaps := summary(out)
			hasNo(t, facts, "operation:")
			has(t, gaps, c.gap)
		})
	}
}

func TestAC_RD_1_AFactoryPipeGivesNoStatus(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts":       mainFile(`app.useGlobalPipes(new ValidationPipe({ exceptionFactory: (e) => e }));`),
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';`, `C`, ``),
		"src/dto.ts": `import { IsString } from 'class-validator';
export class Dto { @IsString() name: string; }`,
		"src/c.controller.ts": `import { Body, Controller, Post, Res } from '@nestjs/common';
import { Dto } from './dto';
@Controller('c')
export class C {
  @Post() a(@Body() body: Dto) {}
  @Post('raw') b(@Res() res: any) { res.status(202).send(); }
}`,
	})
	facts, gaps := summary(out)
	hasNo(t, facts, "invalid_input")
	hasNo(t, facts, "outcome:POST /c/raw")
	has(t, gaps, "unsupported_syntax ValidationPipe", "unsupported_syntax C.b")
}

func TestAC_RD_1_DetectsNoFrameworkElsewhere(t *testing.T) {
	out := readProject(t, map[string]string{"package.json": `{"dependencies":{"express":"5.0.0"}}`,
		"src/a.ts": `export const a = 1;`})
	if len(out.Frameworks) != 0 || len(out.Facts) != 0 {
		t.Errorf("got %+v", out)
	}
}

func TestAC_RD_1_UnreadableProjectSaysSo(t *testing.T) {
	out := readProject(t, map[string]string{"src/a.ts": `export const a = 1;`})
	_, gaps := summary(out)
	has(t, gaps, "unsupported_syntax nestjs")
}

func TestPackDescribesItself(t *testing.T) {
	p := Pack{}
	if p.Name() != "nestjs" || len(p.Capabilities()) == 0 || len(p.Languages()) != 1 {
		t.Error("incomplete pack")
	}
	for i, r := range p.Rules() {
		if r.DocURL == "" || r.Status == 0 || !strings.HasPrefix(r.ID, "nestjs.") {
			t.Error("rule " + strconv.Itoa(i))
		}
	}
	if len(p.Rules()) != 4 {
		t.Error("rules not loaded")
	}
}
