package spring

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const createController = `package a.b.c;
import jakarta.validation.Valid;
import org.springframework.web.bind.annotation.*;
@RestController class C {
    @PostMapping("/x") void create(@Valid @RequestBody Body body) {}
}
record Body(String name) {}
`

func outcomeIDs(out knowledge.Extraction) []string {
	var ids []string
	for _, f := range out.Facts {
		if f.Kind == knowledge.KindOutcome && f.Value.Condition == knowledge.ConditionInvalidInput {
			ids = append(ids, f.ID+" "+string(f.Origin()))
		}
	}
	return ids
}

// The default status of a failed validation holds only when nothing of the
// project takes the failure.
func TestValidationDefaultYieldsToProjectHandlers(t *testing.T) {
	const head = `package a.b.c;
import org.springframework.web.bind.annotation.*;
import org.springframework.http.*;
`
	entity := func(body string) string {
		return head + "@ControllerAdvice class E extends ResponseEntityExceptionHandler {\n" + body + "}\n"
	}
	handler := func(exception, status string) string {
		return head + "@ControllerAdvice class E { @ExceptionHandler(" + exception + ".class)\n" +
			"@ResponseStatus(HttpStatus." + status + ") void handle() {} }\n"
	}
	const override = "protected ResponseEntity<Object> handleMethodArgumentNotValid(Exception e, HttpHeaders h, HttpStatusCode status, Object r) {\n"
	tests := []struct {
		name, advice, want string
	}{
		{"no handler", "", "outcome:POST /x:invalid_input:400 framework_rule"},
		{"library handler alone", entity(""), "outcome:POST /x:invalid_input:400 framework_rule"},
		{"bind exception", handler("BindException", "CONFLICT"), "outcome:POST /x:invalid_input:409 derived"},
		{"throwable", handler("Throwable", "BAD_GATEWAY"), "outcome:POST /x:invalid_input:502 derived"},
		{"runtime does not apply", handler("RuntimeException", "CONFLICT"), "outcome:POST /x:invalid_input:400 framework_rule"},
		{"handed on", entity(override + "return super.handleMethodArgumentNotValid(e, h, status, r); }"), "outcome:POST /x:invalid_input:400 derived"},
		{"literal to internal", entity(override + "return handleExceptionInternal(e, null, h, HttpStatus.CONFLICT, r); }"), "outcome:POST /x:invalid_input:409 derived"},
		{"internal replaces", entity("protected ResponseEntity<Object> handleExceptionInternal(Exception e, Object b, HttpHeaders h, HttpStatusCode s, Object r) {\n" +
			"return new ResponseEntity<>(b, h, HttpStatus.UNPROCESSABLE_ENTITY); }"), "outcome:POST /x:invalid_input:422 derived"},
		{"internal keeps", entity("protected ResponseEntity<Object> handleExceptionInternal(Exception e, Object b, HttpHeaders h, HttpStatusCode s, Object r) {\n" +
			"return super.handleExceptionInternal(e, b, h, s, r); }"), "outcome:POST /x:invalid_input:400 framework_rule"},
		{"unreadable", entity(override + "return ResponseEntity.status(pick(e)).build(); }"), ""},
		{"two advices", handler("Exception", "CONFLICT") + "@ControllerAdvice class F { @ExceptionHandler(BindException.class)\n@ResponseStatus(HttpStatus.GONE) void h() {} }", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"C.java": createController}
			if tt.advice != "" {
				files["E.java"] = tt.advice
			}
			out := analyse(t, write(t, files))
			// Without a build file the version is unknown.
			want := strings.Replace(tt.want, "framework_rule", "hypothesis", 1)
			got := strings.Join(outcomeIDs(out), ",")
			if got != want {
				t.Errorf("outcomes = %q, want %q (gaps %+v)", got, want, out.Gaps)
			}
			if tt.want == "" && !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Operation == "POST /x" }) {
				t.Errorf("no gap for the operation: %+v", out.Gaps)
			}
		})
	}
}

func TestInterfacesAndSilentControllers(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"org/springframework/samples/shop/web/C.java": `package org.springframework.samples.shop.web;
import org.springframework.web.bind.annotation.*;
import org.springframework.samples.shop.rest.ThingsApi;
@RestController @RequestMapping("/api") public class C implements ThingsApi {
    public String list() { return ""; }
}`,
		"org/springframework/samples/shop/web/Empty.java": `package org.springframework.samples.shop.web;
@org.springframework.web.bind.annotation.RestController public class Empty {}`,
	}))
	var got []string
	for _, g := range out.Gaps {
		got = append(got, string(g.Reason)+" "+g.Symbol)
	}
	slices.Sort(got)
	want := []string{"generated_code C", "unsupported_syntax Empty"}
	if !slices.Equal(got, want) {
		t.Errorf("gaps = %v, want %v", got, want)
	}
}

func TestProvidedImplementationsAreBoundaries(t *testing.T) {
	out := analyse(t, write(t, map[string]string{"C.java": `package p;
import org.springframework.web.bind.annotation.*;
@RestController class C {
    private final Repo repo; private final Sql sql; private final Client client; private final Other other;
    @GetMapping("/x") ResponseEntity x() { repo.save(); sql.find(); client.call(); other.run(); return ResponseEntity.ok(1); }
    @RequestMapping(path = "/y", method = {RequestMethod.GET, RequestMethod.POST}) ResponseEntity y() { return ResponseEntity.ok(1); }
}
interface Repo extends org.springframework.data.repository.CrudRepository<String, Long> {}
@org.apache.ibatis.annotations.Mapper interface Sql { void find(); }
@org.springframework.cloud.openfeign.FeignClient("a") interface Client { void call(); }
interface Other { void run(); }
`}))
	var dispatch, untyped []string
	for _, g := range out.Gaps {
		switch {
		case g.Reason == knowledge.GapDynamicDispatch:
			dispatch = append(dispatch, g.Symbol+" "+g.Operation)
		case g.Symbol == "C.y":
			untyped = append(untyped, g.Operation)
		}
	}
	if !slices.Equal(dispatch, []string{"Other.run GET /x"}) {
		t.Errorf("dynamic_dispatch = %v", dispatch)
	}
	slices.Sort(untyped)
	if !slices.Equal(untyped, []string{"GET /y", "POST /y"}) {
		t.Errorf("one untyped response gap per operation, got %v", untyped)
	}
	for _, id := range []string{"call:C.x:Repo.save", "call:C.x:Sql.find", "call:C.x:Client.call"} {
		if _, ok := factsByID(out)[id]; !ok {
			t.Errorf("missing %s", id)
		}
	}
}

func TestBodiesAndCallsThatTheSchemaDoesNotShow(t *testing.T) {
	out := analyse(t, write(t, map[string]string{
		"pom.xml": "<project><dependencies><dependency><artifactId>spring-boot-starter-web</artifactId></dependency></dependencies></project>",
		"src/main/resources/application.properties": "spring.jackson.deserialization.UNWRAP_ROOT_VALUE=true\n",
		"src/main/java/p/C.java": `package p;
import org.springframework.web.bind.annotation.*;
import org.springframework.validation.annotation.Validated;
import jakarta.validation.Valid;
@RestController class C {
    private final S service;
    @PostMapping("/x") void x(@RequestBody B body) { service.save(body); }
}
@Validated class S { void save(@Valid B body) {} }
record B(String name) {}
`,
	}))
	if v := factsByID(out)["parameter:POST /x:body"].Value; v.Type != "object" || v.Schema != "" {
		t.Errorf("wrapped body = %+v", v)
	}
	for _, symbol := range []string{"C.x", "S", "spring.jackson.deserialization.unwrap-root-value"} {
		if !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Symbol == symbol }) {
			t.Errorf("no gap %s: %+v", symbol, out.Gaps)
		}
	}
}

func TestDelegatingOverloadsAndCaughtLibraryExceptions(t *testing.T) {
	out := analyse(t, write(t, map[string]string{"C.java": `package p;
import org.springframework.web.bind.annotation.*;
import org.springframework.security.core.AuthenticationException;
import org.springframework.security.core.userdetails.UsernameNotFoundException;
@RestController class C {
    @GetMapping("/x") void x() {
        try { token("a"); } catch (AuthenticationException e) { }
    }
    String token(String name) { return token(1); }
    String token(Integer id) { throw new UsernameNotFoundException("x"); }
}
`}))
	if len(out.Gaps) != 0 {
		t.Errorf("gaps = %+v", out.Gaps)
	}
}

func TestAdvicesStayInTheirService(t *testing.T) {
	pom := "<project><dependencies><dependency><artifactId>spring-boot-starter-web</artifactId></dependency></dependencies></project>"
	controller := func(name string) string {
		return "package " + name + "; import org.springframework.web.bind.annotation.*;\n" +
			"@RestController class C { @GetMapping(\"/" + name + "\") void x() { throw new IllegalStateException(); } }"
	}
	advice := func(name, status string) string {
		return "package " + name + "; import org.springframework.web.bind.annotation.*; import org.springframework.http.*;\n" +
			"@RestControllerAdvice class E" + status + " { @ExceptionHandler(IllegalStateException.class)\n" +
			"@ResponseStatus(HttpStatus." + status + ") void h() {} }"
	}
	out := analyse(t, write(t, map[string]string{
		"a/pom.xml": pom, "b/pom.xml": pom, "shared/pom.xml": pom,
		"a/src/main/java/a/C.java": controller("a"), "a/src/main/java/a/E.java": advice("a", "CONFLICT"),
		"b/src/main/java/b/C.java":      controller("b"),
		"shared/src/main/java/s/E.java": advice("s", "GONE"),
	}))
	facts := factsByID(out)
	for _, id := range []string{
		"outcome:GET /b:exception:IllegalStateException:410",
	} {
		if _, ok := facts[id]; !ok {
			t.Errorf("missing %s: %+v", id, out.Gaps)
		}
	}
	if _, ok := facts["outcome:GET /b:exception:IllegalStateException:409"]; ok {
		t.Error("an advice of another service was applied")
	}
}
