package nestjs

import (
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const getController = `import { Controller, Get } from '@nestjs/common';
@Controller('c')
export class C { @Get() a() {} }`

func TestAC_RD_1_ListsFromConstantsAndSpreads(t *testing.T) {
	out := readProject(t, map[string]string{
		"tsconfig.json": `{"compilerOptions":{"paths":{"src/*":["./src/*"]}}}`,
		"src/main.ts":   mainFile(``),
		"src/app.module.ts": `import { Module } from '@nestjs/common';
import { controllers } from 'src/controllers/index.js';
const imports = [];
@Module({ imports: [...imports], controllers: [...controllers] })
export class AppModule {}`,
		"src/controllers/index.ts": `import { C } from 'src/controllers/c.controller.js';
export const controllers = [C];`,
		"src/controllers/c.controller.ts": getController,
		"src/describe.ts": `import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';
export async function describeApi() { const app = await NestFactory.create<any>(AppModule); }`,
	})
	facts, gaps := summary(out)
	has(t, facts, "operation:GET /c")
	if len(gaps) != 0 || len(facts) != 2 {
		t.Errorf("the program that does not listen serves nothing: %v %v", facts, gaps)
	}
}

func TestAC_RD_1_ConditionalModulesAreAGapForWhatDiffers(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": `import { Module } from '@nestjs/common';
import { C } from './c.controller';
import { LocalModule, CloudModule } from './files.module';
const uploader = process.env.DRIVER === 'local' ? LocalModule : CloudModule;
@Module({ imports: [uploader], controllers: [C] })
export class AppModule {}`,
		"src/c.controller.ts": getController,
		"src/files.module.ts": `import { Module, Controller, Get } from '@nestjs/common';
@Controller('local') export class Local { @Get() a() {} }
@Controller('cloud') export class Cloud { @Get() a() {} }
@Module({ controllers: [Local] }) export class LocalModule {}
@Module({ controllers: [Cloud] }) export class CloudModule {}`,
	})
	facts, gaps := summary(out)
	has(t, facts, "operation:GET /c")
	hasNo(t, facts, "local")
	hasNo(t, facts, "cloud")
	has(t, gaps, "dynamic_dispatch conditional registration")
	if len(gaps) != 1 || len(out.Gaps[0].Candidates) != 2 {
		t.Errorf("one gap with both controllers: %+v", out.Gaps)
	}
}

func TestAC_RD_8_ProvidersChosenByAConditionAreNotAssumed(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(``),
		"src/app.module.ts": `import { Module } from '@nestjs/common';
import { C } from './c.controller';
import { Store, A, B } from './store';
@Module({ providers: [{ provide: Store, useClass: A }] }) class AModule {}
@Module({ providers: [{ provide: Store, useClass: B }] }) class BModule {}
@Module({ imports: [process.env.DB ? AModule : BModule], controllers: [C] })
export class AppModule {}`,
		"src/store.ts": `export abstract class Store { abstract save(): void }
export class A extends Store { save() {} }
export class B extends Store { save() {} }`,
		"src/c.controller.ts": `import { Controller, Post } from '@nestjs/common';
import { Store } from './store';
@Controller('c')
export class C { constructor(private store: Store) {} @Post() a() { this.store.save(); } }`,
	})
	facts, gaps := summary(out)
	hasNo(t, facts, "call:")
	has(t, gaps, "multiple_implementations Store.save")
}

func TestAC_RD_17_PrefixFromConfiguration(t *testing.T) {
	cases := map[string]struct{ load, extra, key, gap string }{
		"registerAs": {`load: [app]`, `const app = registerAs('app', () => ({ apiPrefix: process.env.API_PREFIX || 'api' }));`,
			`app.apiPrefix`, "API_PREFIX"},
		"factory": {`load: [settings]`, `const settings = () => { return { http: { prefix: process.env.HTTP_PREFIX ?? 'api' } }; };`,
			`http.prefix`, "HTTP_PREFIX"},
		"joi":   {`validationSchema: Joi.object({ PREFIX: Joi.string().default('api') })`, ``, `PREFIX`, "PREFIX"},
		"class": {`validate`, `class Env { @IsString() PREFIX: string = 'api'; }`, `PREFIX`, "PREFIX"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			out := readProject(t, map[string]string{
				"src/main.ts": `import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';
async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  const configService = app.get(ConfigService);
  app.setGlobalPrefix(configService.getOrThrow('` + c.key + `', { infer: true }));
  await app.listen(3000);
}`,
				"src/app.module.ts": `import { Module } from '@nestjs/common';
import { ConfigModule, registerAs } from '@nestjs/config';
import { IsString } from 'class-validator';
import { C } from './c.controller';
` + c.extra + `
@Module({ imports: [ConfigModule.forRoot({ ` + c.load + ` })], controllers: [C] })
export class AppModule {}`,
				"src/c.controller.ts": getController,
			})
			facts, gaps := summary(out)
			has(t, facts, "operation:GET /api/c")
			has(t, gaps, "dynamic_route "+c.gap)
			if len(gaps) != 1 {
				t.Errorf("one gap per setting: %v", gaps)
			}
		})
	}
}

func TestAC_RD_1_FactoriesBodyKeysAliasesAndDeepImports(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts": mainFile(`app.useGlobalPipes(new ValidationPipe({
    errorHttpStatusCode: 400,
    exceptionFactory: (e) => { return new UnprocessableEntityException(e); },
  }));`) + "\nimport { UnprocessableEntityException } from '@nestjs/common';",
		"src/app.module.ts": moduleFile(`import { C } from './c.controller';`, `C`, ``),
		"src/dto.ts": `import { IsString } from 'class-validator';
export class Dto { @IsString() name: string; }
export type Maybe<T> = T | null;`,
		"src/c.controller.ts": `import { Body, Controller, Post } from '@nestjs/common';
import { HttpException } from '@nestjs/common/exceptions/http.exception';
import { Dto, Maybe } from './dto';
@Controller('c')
export class C {
  @Post() a(@Body('user') body: Dto): Promise<Maybe<Dto>> { if (!body) throw new HttpException('no', 401); return null; }
}`,
	})
	facts, gaps := summary(out)
	has(t, facts, "parameter:POST /c:body.user",
		"outcome:POST /c:invalid_input:422 derived",
		"outcome:POST /c:unauthenticated:401 declared")
	if len(gaps) != 0 {
		t.Errorf("gaps: %v", gaps)
	}
	for _, f := range out.Facts {
		if f.Kind == knowledge.KindResponseSchema && f.Value.Schema != "Dto" {
			t.Errorf("response: %+v", f.Value)
		}
	}
}

func TestAC_RD_1_OneGapForEachCause(t *testing.T) {
	out := readProject(t, map[string]string{
		"src/main.ts":       mainFile(``),
		"src/app.module.ts": moduleFile(``, ``, ``),
		"src/a.ts":          strings.Replace(getController, "class C", "class A", 1),
		"src/b.ts":          strings.Replace(getController, "class C", "class B", 1),
	})
	_, gaps := summary(out)
	has(t, gaps, "dynamic_dispatch controllers")
	if len(gaps) != 1 || len(out.Gaps[0].Candidates) != 2 {
		t.Errorf("gaps: %+v", out.Gaps)
	}
}
