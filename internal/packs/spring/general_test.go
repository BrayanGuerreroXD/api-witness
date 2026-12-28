package spring

import (
	"slices"
	"strconv"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// shop uses patterns that no fixture has.
var shop = map[string]string{
	"build.gradle": "plugins { id 'org.springframework.boot' version '3.3.0' }\ndependencies { implementation 'org.springframework.boot:spring-boot-starter-web' }\n",
	"src/main/resources/application.properties": "server.servlet.context-path=/v1\n",
	"src/test/java/x/FakeController.java": `package x;
import org.springframework.web.bind.annotation.*;
@RestController class FakeController { @GetMapping("/fake") void fake() {} }`,
	"src/main/java/x/Crud.java": `package x;
import org.springframework.web.bind.annotation.*;
public abstract class Crud<T> {
    @GetMapping("/{id:\\d+}")
    public T one(@PathVariable long id) { return load(id); }
    protected abstract T load(long id);
}`,
	"src/main/java/x/PetApi.java": `package x;
import org.springframework.web.bind.annotation.*;
import java.util.List;
public interface PetApi {
    @PostMapping("/search")
    List<Pet> search(@RequestBody Query query);
}`,
	"src/main/java/x/PetController.java": `package x;
import static x.Paths.PETS;
import org.springframework.web.bind.annotation.*;
import org.springframework.web.server.ResponseStatusException;
import org.springframework.http.*;
import java.util.List;
@RestController
@RequestMapping(PETS + "/all")
public class PetController extends Crud<Pet> implements PetApi {
    private final PetService service;
    PetController(PetService service) { this.service = service; }
    protected Pet load(long id) { return service.load(id); }
    @Override
    public List<Pet> search(Query query) { return service.search(query); }
    @PutMapping
    public ResponseEntity<Pet> put(@RequestBody Pet pet) {
        try {
            service.risky();
        } catch (IllegalStateException e) {
            return new ResponseEntity<>(HttpStatus.GONE);
        }
        return ResponseEntity.of(service.find(pet));
    }
}`,
	"src/main/java/x/Paths.java": `package x; public interface Paths { String PETS = "/pets"; }`,
	"src/main/java/x/Pet.java": `package x;
import com.fasterxml.jackson.annotation.*;
public class Pet extends Base {
    @JsonProperty("pet_name") private String name;
    @JsonIgnore private String secret;
    private Pet parent;
    public String getName() { return name; }
}
class Base { private java.util.UUID id; }`,
	"src/main/java/x/Query.java": `package x; public record Query(@jakarta.validation.constraints.Size(max = Query.MAX) String text) { static final int MAX = 5 * 1; }`,
	"src/main/java/x/PetService.java": `package x;
import org.springframework.stereotype.Service;
@Service
public class PetService {
    private final PetRepository repository;
    private final Notifier notifier;
    PetService(PetRepository repository, Notifier notifier) { this.repository = repository; this.notifier = notifier; }
    Pet load(long id) { return repository.findById(id).orElseThrow(PetMissing::new); }
    java.util.List<Pet> search(Query q) { notifier.send(); loop(1); return List.of(); }
    void loop(int n) { loop(n); }
    void risky() { throw new IllegalStateException("caught by the caller"); }
    java.util.Optional<Pet> find(Pet p) { throw new QuotaException(); }
}`,
	"src/main/java/x/PetRepository.java": `package x; public interface PetRepository extends org.springframework.data.jpa.repository.JpaRepository<Pet, Long> {}`,
	"src/main/java/x/Notifier.java":      `package x; public interface Notifier { void send(); }`,
	"src/main/java/x/PetMissing.java":    `package x; public class PetMissing extends RuntimeException {}`,
	"src/main/java/x/QuotaException.java": `package x;
import org.springframework.http.HttpStatus;
import org.springframework.web.server.ResponseStatusException;
public class QuotaException extends ResponseStatusException { QuotaException() { super(HttpStatus.TOO_MANY_REQUESTS); } }`,
	"src/main/java/x/Errors.java": `package x;
import org.springframework.web.bind.annotation.*;
import org.springframework.http.*;
@RestControllerAdvice
public class Errors {
    @ExceptionHandler
    ProblemDetail missing(PetMissing e) { return ProblemDetail.forStatusAndDetail(HttpStatus.NOT_FOUND, "no"); }
}`,
}

func TestPatternsBeyondTheFixtures(t *testing.T) {
	out := analyse(t, write(t, shop))
	facts := factsByID(out)
	operationIDs := operations(out)
	slices.Sort(operationIDs)
	want := []string{"GET /v1/pets/all/{id}", "POST /v1/pets/all/search", "PUT /v1/pets/all"}
	if !slices.Equal(operationIDs, want) {
		t.Fatalf("operations = %v, want %v", operationIDs, want)
	}
	for _, id := range []string{
		"parameter:POST /v1/pets/all/search:body",
		"outcome:GET /v1/pets/all/{id}:exception:PetMissing:404",
		"outcome:PUT /v1/pets/all:success:200",
		"outcome:PUT /v1/pets/all:not_found:404",
		"outcome:PUT /v1/pets/all:exception:QuotaException:429",
		"response_schema:GET /v1/pets/all/{id}:success",
		"schema_field:Pet.pet_name", "schema_field:Pet.id", "schema_field:Pet.parent",
		"constraint:Query.text:size",
		"call:PetController.load:PetService.load",
		"call:PetService.load:PetRepository.findById",
		"call:PetService.search:Notifier.send",
	} {
		if _, ok := facts[id]; !ok {
			t.Errorf("missing %s", id)
		}
	}
	for _, id := range []string{"schema_field:Pet.secret", "schema_field:Pet.name"} {
		if _, ok := facts[id]; ok {
			t.Errorf("unexpected %s", id)
		}
	}
	var gaps []string
	for _, g := range out.Gaps {
		gaps = append(gaps, string(g.Reason)+" "+g.Symbol)
	}
	slices.Sort(gaps)
	// GONE has no named condition and the notifier has no implementation. loop
	// calls itself, which hides nothing and is no gap.
	wantGaps := []string{
		"dynamic_dispatch Notifier.send", "unsupported_syntax PetController.put",
	}
	if !slices.Equal(gaps, wantGaps) {
		t.Errorf("gaps = %v, want %v", gaps, wantGaps)
	}
	if t.Failed() {
		for _, f := range out.Facts {
			t.Log(f.ID)
		}
	}
}

func TestChainDeeperThanTheLimit(t *testing.T) {
	source := `package x;
import org.springframework.web.bind.annotation.*;
@RestController class C {
    @GetMapping("/deep") void deep() { m0(); }
`
	for i := range maxCallDepth + 2 {
		source += "    void m" + strconv.Itoa(i) + "() { m" + strconv.Itoa(i+1) + "(); }\n"
	}
	out := analyse(t, write(t, map[string]string{"x/C.java": source + "}\n"}))
	if !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached }) {
		t.Errorf("gaps = %+v", out.Gaps)
	}
}
