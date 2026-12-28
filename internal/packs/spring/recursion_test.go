package spring

import (
	"slices"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const menuController = `package menu;
import org.springframework.web.bind.annotation.*;
@RestController
class MenuController {
    private final Menus menus;
    MenuController(Menus menus) { this.menus = menus; }
    @GetMapping("/menu")
    Node tree() { return menus.build(1); }
}
`

const menusService = `package menu;
import org.springframework.stereotype.Service;
@Service
class Menus {
    Node build(int id) {
        Node node = new Node();
        if (id < 5) { node.child = build(id + 1); }
        if (id > 9) { throw new MissingMenu(); }
        return again(node);
    }
    Node again(Node node) { return node.child == null ? node : again(node.child); }
}
`

// A recursion hides nothing: what follows it is still read, and no gap says
// otherwise.
func TestRecursionIsNotALimit(t *testing.T) {
	out, err := Pack{}.Extract(t.Context(), index(t, map[string]string{
		"src/main/java/menu/MenuController.java": menuController,
		"src/main/java/menu/Menus.java":          menusService,
		"src/main/java/menu/Node.java":           "package menu;\nclass Node { Node child; }\n",
		"src/main/java/menu/MissingMenu.java": "package menu;\nimport org.springframework.http.HttpStatus;\n" +
			"import org.springframework.web.bind.annotation.ResponseStatus;\n" +
			"@ResponseStatus(HttpStatus.NOT_FOUND)\nclass MissingMenu extends RuntimeException {}\n",
	}), nil)
	if err != nil {
		t.Fatal(err)
	}
	if i := slices.IndexFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapLimitReached }); i >= 0 {
		t.Errorf("gap: %+v", out.Gaps[i])
	}
	if !slices.ContainsFunc(out.Facts, func(f knowledge.Fact) bool {
		return f.Kind == knowledge.KindOutcome && f.Value.Status == 404
	}) {
		t.Error("the outcome after the recursion was not read")
	}
}
