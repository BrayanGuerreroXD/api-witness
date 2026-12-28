package nestjs

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const denseServices = 80

// dense builds a project in which everything refers to everything before it:
// services, modules chosen by conditions, lists that spread themselves and
// interfaces that inherit each other.
func dense() map[string]string {
	const services, types, modules = denseServices, 40, 16
	files := map[string]string{"src/main.ts": mainFile(``)}
	var imports, names, routes, injected strings.Builder
	for i := range services {
		var uses, params, calls strings.Builder
		for j := range 12 {
			other := (i + j*7 + 1) % services
			fmt.Fprintf(&uses, "import { S%d } from './s%d';\n", other, other)
			fmt.Fprintf(&params, "private s%d: S%d, ", other, other)
			fmt.Fprintf(&calls, "this.s%d.run(); this.s%d.more(); ", other, other)
		}
		files[fmt.Sprintf("src/s%d.ts", i)] = fmt.Sprintf("%sexport class S%d {\n constructor(%s) {}\n run() { %s }\n more() { %s }\n}",
			uses.String(), i, params.String(), calls.String(), calls.String())
		fmt.Fprintf(&imports, "import { S%d } from './s%d';\n", i, i)
		fmt.Fprintf(&injected, "private s%d: S%d, ", i, i)
		fmt.Fprintf(&routes, "@Get('r%d') r%d(@Query('q') q: U%d): T%d { this.s%d.run(); return null; }\n", i, i, types-1, types-1, i)
		fmt.Fprintf(&routes, "@Post('g%d' + p%d) g%d(@Body() b: G%d<string>): void {}\n", i, types-1, i, types-1)
	}
	var shapes strings.Builder
	shapes.WriteString("export interface T0 { a: string }\n")
	for i := 1; i < types; i++ {
		var parents []string
		for j := max(0, i-10); j < i; j++ {
			parents = append(parents, fmt.Sprintf("T%d", j))
		}
		fmt.Fprintf(&shapes, "export interface T%d extends %s { f%d: T%d }\n", i, strings.Join(parents, ", "), i, i-1)
	}
	var mods strings.Builder
	mods.WriteString("@Module({}) export class M0 {}\n")
	for i := 1; i < modules; i++ {
		fmt.Fprintf(&mods, "const l%d = [...l%d, ...l%d, ...l%d];\n", i, i-1, i-1, i-1)
		fmt.Fprintf(&mods, "@Module({ imports: [process.env.X ? M%d : M%d, ...l%d] }) export class M%d {}\n", i-1, i-1, i, i)
	}
	names.WriteString("C")
	// Constants, unions and generics made of several copies of the one before.
	shapes.WriteString("export const p0 = 'x';\nexport type U0 = 'a' | 'b';\nexport class G0<T> { v: T }\n")
	for i := 1; i < types; i++ {
		fmt.Fprintf(&shapes, "export const p%d = p%d + p%d + p%d + p%d;\n", i, i-1, i-1, i-1, i-1)
		fmt.Fprintf(&shapes, "export type U%d = U%d | U%d | U%d;\n", i, i-1, i-1, i-1)
		fmt.Fprintf(&shapes, "export class G%d<T> { v: G%d<G%d<T, T, T>> }\n", i, i-1, i-1)
	}
	files["src/types.ts"] = shapes.String()
	files["src/app.module.ts"] = "import { Module } from '@nestjs/common';\nimport { C } from './c.controller';\n" +
		"const l0 = [];\n" + mods.String() +
		fmt.Sprintf("@Module({ imports: [M%d], controllers: [%s] }) export class AppModule {}", modules-1, names.String())
	files["src/c.controller.ts"] = "import { Body, Controller, Get, Post, Query } from '@nestjs/common';\n" + imports.String() +
		fmt.Sprintf("import { T%d, U%d, G%d, p%d } from './types';\n@Controller('c')\nexport class C {\n constructor(%s) {}\n%s}",
			types-1, types-1, types-1, types-1, injected.String(), routes.String())
	return files
}

func TestAC_RD_7_DenseProjectIsBounded(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	peak := watchHeap(t)
	start := time.Now()
	first := readProject(t, dense())
	t.Logf("read in %v: %d facts, %d gaps", time.Since(start), len(first.Facts), len(first.Gaps))
	heap := peak()
	t.Logf("peak heap: %d MB", heap>>20)
	if heap > 500<<20 {
		t.Errorf("peak heap %d MB, want under 500 MB", heap>>20)
	}
	if ctx.Err() != nil {
		t.Fatal("the analysis of a dense project must be bounded")
	}
	if !slices.ContainsFunc(first.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached }) {
		t.Error("a budget that stops the reading must say so")
	}
	if ops := len(operations(first)); ops < denseServices {
		t.Errorf("operations: %d", ops)
	}
	a, _ := json.Marshal(first.Facts)
	b, _ := json.Marshal(readProject(t, dense()).Facts)
	if string(a) != string(b) {
		t.Error("two runs must give the same facts")
	}
}

// watchHeap samples the heap until the returned function is called, which
// gives the peak. A heap far over the limit stops the test binary, so that a
// mistake cannot take the machine down.
func watchHeap(t *testing.T) func() uint64 {
	t.Helper()
	runtime.GC()
	var peak atomic.Uint64
	done, stopped := make(chan struct{}), make(chan struct{})
	sample := func() {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		peak.Store(max(peak.Load(), m.HeapAlloc))
		if m.HeapAlloc > 2<<30 {
			panic("the heap passed 2 GB")
		}
	}
	go func() {
		defer close(stopped)
		for {
			sample()
			select {
			case <-done:
				return
			case <-time.After(20 * time.Millisecond):
			}
		}
	}()
	return func() uint64 {
		close(done)
		<-stopped
		return peak.Load()
	}
}
