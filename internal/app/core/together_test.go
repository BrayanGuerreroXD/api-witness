package core

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// analyseDir runs the shipped packs over a folder.
func analyseDir(t *testing.T, dir string) knowledge.Extraction {
	t.Helper()
	registry, err := DefaultRegistry()
	if err != nil {
		t.Fatal(err)
	}
	root, err := project.NewRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	index, err := reader.Build(context.Background(), root, reader.Options{Languages: registry.Languages()}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	out, err := registry.Analyze(context.Background(), index)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// sideBySide copies fixtures into one repository, each in the folder of its
// framework.
func sideBySide(t *testing.T, fixtures ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, fixture := range fixtures {
		framework, _, _ := strings.Cut(fixture, "/")
		source := os.DirFS(filepath.Join("..", "..", "..", "testdata", filepath.FromSlash(fixture)))
		if err := os.CopyFS(filepath.Join(dir, framework), source); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// factIDs lists the ids, without the mark of a schema renamed to keep it apart.
func factIDs(out knowledge.Extraction) []string {
	mark := regexp.MustCompile(`@(express|fastapi|nestjs|spring)\b`)
	var ids []string
	for _, f := range out.Facts {
		ids = append(ids, mark.ReplaceAllString(f.ID, ""))
	}
	slices.Sort(ids)
	return ids
}

// foldersOf lists the top folders that the evidence of a fact points into.
func foldersOf(f knowledge.Fact) []string {
	var out []string
	add := func(path string) {
		if folder, _, ok := strings.Cut(path, "/"); ok && !slices.Contains(out, folder) {
			out = append(out, folder)
		}
	}
	for _, e := range f.Evidence {
		if e.Source != nil {
			add(e.Source.Path)
		}
		for _, part := range e.Parts {
			add(part.Path)
		}
		if e.Rule != nil {
			add(e.Rule.Trigger.Path)
		}
	}
	return out
}

func TestAC_RD_1_FourFrameworksSideBySide(t *testing.T) {
	fixtures := []string{"spring/orders-webflux", "fastapi/orders-api", "nestjs/users-api", "express/loose"}
	var want []string
	gaps := 0
	for _, fixture := range fixtures {
		alone := analyseDir(t, sideBySide(t, fixture))
		want = append(want, factIDs(alone)...)
		gaps += len(alone.Gaps)
	}
	slices.Sort(want)
	out := analyseDir(t, sideBySide(t, fixtures...))
	got := factIDs(out)
	for _, id := range got {
		if !slices.Contains(want, id) {
			t.Errorf("only together: %s", id)
		}
	}
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Errorf("only alone: %s", id)
		}
	}
	if len(got) != len(want) || len(out.Gaps) != gaps {
		t.Errorf("%d facts and %d gaps together, %d and %d apart", len(got), len(out.Gaps), len(want), gaps)
	}
	// A reference to a renamed schema finds its fields.
	for _, f := range out.Facts {
		_, name, renamed := strings.Cut(f.Value.Type, "ref:")
		if renamed && strings.Contains(name, "@") {
			subject := strings.TrimRight(name, ">") + "."
			if !slices.ContainsFunc(out.Facts, func(field knowledge.Fact) bool {
				return field.Kind == knowledge.KindSchemaField && strings.HasPrefix(field.Subject, subject)
			}) {
				t.Errorf("%s refers to a schema without fields: %s", f.ID, name)
			}
		}
	}
	for _, f := range out.Frameworks {
		if folder, _, _ := strings.Cut(f.Evidence.Path, "/"); !strings.HasPrefix(f.Name, folder) {
			t.Errorf("%s claims the project of %s", f.Name, folder)
		}
	}
}

// The four "users" projects list the same operations.
func TestAC_RD_1_EqualOperationsAreNeverMixed(t *testing.T) {
	out := analyseDir(t, sideBySide(t, "spring/users-mvc", "fastapi/users-api", "nestjs/users-api", "express/users-api"))
	owner := map[string]string{}
	for _, f := range out.Facts {
		if strings.Contains(f.ID, "~") {
			t.Errorf("one operation or schema states two things: %s", f.ID)
		}
		folders := foldersOf(f)
		if len(folders) > 1 {
			t.Errorf("%s rests on several applications: %v", f.ID, folders)
		}
		if f.Operation == "" || len(folders) == 0 {
			continue
		}
		if first, ok := owner[f.Operation]; ok && first != folders[0] {
			t.Errorf("%s: %s comes from %s and %s", f.Operation, f.ID, first, folders[0])
		}
		owner[f.Operation] = folders[0]
	}
	if len(owner) != 5 {
		t.Errorf("%d operations", len(owner))
	}
	told := 0
	for _, g := range out.Gaps {
		if strings.Contains(g.Message, "also listed by") {
			told++
		}
	}
	if told == 0 {
		t.Error("the applications that were left out need a gap")
	}
}

func TestAC_RD_1_ExpressInsideNestJSIsReportedOnce(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "package.json"),
		`{"dependencies":{"@nestjs/core":"11.0.0","@nestjs/common":"11.0.0","express":"5.0.0"}}`)
	write(t, filepath.Join(dir, "src", "main.ts"), `import { NestFactory } from '@nestjs/core';
import express from 'express';
import { AppModule } from './app.module';

async function bootstrap() {
  const server = express();
  server.get('/health', (req, res) => res.send('ok'));
  const app = await NestFactory.create(AppModule);
  app.use('/health', server);
  await app.listen(3000);
}
bootstrap();
`)
	write(t, filepath.Join(dir, "src", "app.module.ts"), `import { Controller, Get, Module } from '@nestjs/common';

@Controller('cats')
export class CatsController {
  @Get()
  list() {
    return [];
  }
}

@Module({ controllers: [CatsController] })
export class AppModule {}
`)
	out := analyseDir(t, dir)
	var operations []string
	for _, f := range out.Facts {
		if f.Kind == knowledge.KindOperation {
			operations = append(operations, f.ID)
		}
	}
	if !slices.Equal(operations, []string{"operation:GET /cats"}) {
		t.Errorf("operations: %v", operations)
	}
	for _, f := range out.Frameworks {
		if f.Name != "nestjs" {
			t.Errorf("%s claims a NestJS project", f.Name)
		}
	}
}

func TestAC_RD_4_AMixedRepositoryGivesTheSameResultTwice(t *testing.T) {
	dir := sideBySide(t, "spring/users-mvc", "fastapi/users-api", "nestjs/users-api", "express/users-api")
	first, err := json.Marshal(analyseDir(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	second, err := json.Marshal(analyseDir(t, dir))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, second) {
		t.Error("two analyses differ")
	}
}
