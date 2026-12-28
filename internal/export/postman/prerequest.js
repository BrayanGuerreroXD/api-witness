if (aw.first) {
    cv.unset("aw.failed");
    cv.unset("aw.pending");
    (aw.reset || []).forEach(function (name) {
        cv.unset(name);
        cv.unset("aw.json." + name);
        cv.unset("aw.esc." + name);
    });
    Object.keys(aw.vars || {}).sort().forEach(function (name) { keep(name, resolve(aw.vars[name])); });
}

// A request that got no answer never reached its tests: it failed.
if (cv.has("aw.pending")) {
    cv.set("aw.failed", "1");
}

var missing = aw.needs.filter(function (name) { return !cv.has("aw.json." + name); });
if (missing.length > 0 || (!aw.always && cv.has("aw.failed"))) {
    pm.execution.skipRequest();
} else {
    cv.set("aw.pending", aw.id);
}
