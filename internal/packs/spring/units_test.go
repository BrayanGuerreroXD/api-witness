package spring

import (
	"context"
	"strconv"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

func index(t *testing.T, files map[string]string) *reader.Index {
	t.Helper()
	root, err := project.NewRoot(write(t, files))
	if err != nil {
		t.Fatal(err)
	}
	idx, err := reader.Build(context.Background(), root, reader.Options{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func TestTypeMapper(t *testing.T) {
	tests := []struct{ java, want string }{
		{"String", "string"}, {"int", "integer"}, {"Long", "integer"}, {"BigDecimal", "number"},
		{"boolean", "boolean"}, {"LocalDate", "date"}, {"Instant", "datetime"}, {"UUID", "uuid"},
		{"byte[]", "binary"}, {"String[]", "array<string>"}, {"Object", "object"},
		{"List<Item>", "array<ref:Item>"}, {"Set<? extends Item>", "array<ref:Item>"},
		{"Map<String, List<Integer>>", "map<array<integer>>"}, {"Mono<ResponseEntity<Item>>", "ref:Item"},
		{"Flux<Item>", "array<ref:Item>"}, {"Optional<String>", "string"},
		{"CompletableFuture<Color>", "string"}, {"java.util.List<java.lang.String>", "array<string>"},
		{"Page<Item>", "ref:Page<Item>"}, {"Box<List<Item>,String>", "ref:Box<array<Item>,string>"},
		{"Box<Page<Map<String, Item>>, int[][]>", "ref:Box<Page<map<Item>>,array<array<integer>>>"},
		{"Page<? extends List<Item>[]>", "ref:Page<array<array<Item>>>"}, {"Box<?, ? super Item>", "ref:Box<unknown,unknown>"},
		{"Item[][]", "array<array<ref:Item>>"}, {"byte[][]", "array<binary>"},
		{"Mono<Void>", "unknown"}, {"ResponseEntity<?>", "unknown"}, {"Vendor", "ref:Vendor"},
	}
	source := "package p; class Item {} class Box<A,B> {} class Page<T> {} enum Color { RED }\nclass Holder {\n"
	for i, tt := range tests {
		source += tt.java + " f" + strconv.Itoa(i) + ";\n"
	}
	a := newAnalysis(context.Background(), index(t, map[string]string{"p/Holder.java": source + "}\n"}), nil)
	a.loadClasses()
	holder := a.classes["p.Holder"]
	for i, tt := range tests {
		got := a.neutral(a.typeOf(holder, holder.fields[i].typ, nil, 0))
		if got != tt.want || !knowledge.ValidType(got) {
			t.Errorf("%s: %s, want %s", tt.java, got, tt.want)
		}
	}
}

func TestVersionDetection(t *testing.T) {
	const web = `<dependencies><dependency><artifactId>spring-boot-starter-web</artifactId></dependency></dependencies>`
	const flux = `dependencies { implementation("org.springframework.boot:spring-boot-starter-webflux") }`
	tests := []struct {
		name            string
		files           map[string]string
		framework, want string
		module          string
	}{
		{"maven parent", map[string]string{"pom.xml": `<project><parent><artifactId>spring-boot-starter-parent</artifactId><version>3.3.1</version></parent>` + web + `</project>`}, "spring-mvc", "3.3.1", ""},
		{"maven bom property", map[string]string{"pom.xml": `<project><properties><boot>3.1.0</boot></properties><dependencyManagement><dependencies><dependency><artifactId>spring-boot-dependencies</artifactId><version>${boot}</version></dependency></dependencies></dependencyManagement>` + web + `</project>`}, "spring-mvc", "3.1.0", ""},
		{"maven plugin", map[string]string{"pom.xml": `<project><build><plugins><plugin><artifactId>spring-boot-maven-plugin</artifactId><version>2.7.2</version></plugin></plugins></build>` + web + `</project>`}, "spring-mvc", "2.7.2", ""},
		{"maven parent module", map[string]string{
			"pom.xml":     `<project><parent><artifactId>spring-boot-starter-parent</artifactId><version>3.2.2</version></parent></project>`,
			"api/pom.xml": `<project><parent><artifactId>root</artifactId><version>1</version></parent>` + web + `</project>`,
		}, "spring-mvc", "3.2.2", "api"},
		{"maven unknown", map[string]string{"pom.xml": `<project>` + web + `</project>`}, "spring-mvc", "", ""},
		{"gradle kotlin plugin", map[string]string{"build.gradle.kts": "plugins { id(\"org.springframework.boot\") version \"3.4.0\" }\n" + flux}, "spring-webflux", "3.4.0", ""},
		{"gradle bom", map[string]string{"build.gradle": "dependencyManagement { imports { mavenBom 'org.springframework.boot:spring-boot-dependencies:3.0.9' } }\n" + flux}, "spring-webflux", "3.0.9", ""},
		{"gradle property", map[string]string{"build.gradle": flux, "gradle.properties": "springBootVersion=3.2.9\n"}, "spring-webflux", "3.2.9", ""},
		{"version catalog", map[string]string{"build.gradle.kts": "dependencies { implementation(libs.spring.boot.starter.web) }", "gradle/libs.versions.toml": "[versions]\nspring-boot = \"3.5.0\"\n"}, "spring-mvc", "3.5.0", ""},
		{"no build file", map[string]string{"A.java": "import org.springframework.web.bind.annotation.GetMapping; class A {}"}, "spring-mvc", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			found, err := Pack{}.Detect(context.Background(), index(t, tt.files))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range found {
				if f.Module == tt.module {
					if f.Name != tt.framework || f.Version != tt.want || f.Evidence.Path == "" {
						t.Errorf("framework = %+v", f)
					}
					return
				}
			}
			t.Errorf("module %q not detected: %+v", tt.module, found)
		})
	}
}

func TestDetectsNothingElsewhere(t *testing.T) {
	found, err := Pack{}.Detect(context.Background(), index(t, map[string]string{
		"pom.xml": `<project><artifactId>plain</artifactId></project>`, "A.java": "class A {}",
	}))
	if err != nil || len(found) != 0 {
		t.Errorf("found = %v, %v", found, err)
	}
}

func TestTestCodeIsRecognised(t *testing.T) {
	for path, want := range map[string]bool{
		"src/test/java/A.java": true, "api/src/integrationTest/java/A.java": true,
		"src/testFixtures/java/A.java": true, "src/main/java/A.java": false,
		"src/main/java/test/A.java": false, "contest/src/main/java/A.java": false,
	} {
		if isTestPath(path) != want {
			t.Errorf("isTestPath(%q) = %v", path, !want)
		}
	}
	for name, want := range map[string]bool{
		"UserTest": true, "UserTests": true, "UserIT": true, "AUDIT": false, "Testimony": false, "Visit": false,
	} {
		if testClass.MatchString(name) != want {
			t.Errorf("testClass(%q) = %v", name, !want)
		}
	}
}
