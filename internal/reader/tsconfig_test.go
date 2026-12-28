package reader

import "testing"

func TestAliasesAreInheritedThroughExtends(t *testing.T) {
	ix := build(t, map[string]string{
		"tsconfig.base.json":     `{"compilerOptions": {"paths": {"@org/common/*": ["./libs/common/src/*"]}}}`,
		"apps/api/tsconfig.json": `{"extends": "../../tsconfig.base.json"}`,
		"libs/common/src/dto.ts": "export class Dto {}\n",
		"apps/api/src/a.ts":      "import { Dto } from '@org/common/dto';\n",
		"tools/b.ts":             "import { Dto } from '@org/common/dto';\n",
		"loop/tsconfig.json":     `{"extends": "./tsconfig"}`,
		"loop/c.ts":              "import { Dto } from '@org/common/dto';\n",
	})
	checkResolve(t, ix, []resolveCase{
		{"apps/api/src/a.ts", "Dto", "libs/common/src/dto#Dto"},
		{"tools/b.ts", "Dto", "libs/common/src/dto#Dto"},
		{"loop/c.ts", "Dto", ""},
	})
}
