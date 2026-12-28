if (aw.first) {
    cv.unset("aw.failed");
    cv.unset("aw.pending");
    (aw.reset || []).forEach(function (name) {
        cv.unset(name);
        cv.unset("aw.json." + name);
        cv.unset("aw.esc." + name);
        cv.unset("aw.url." + name);
    });
    Object.keys(aw.vars || {}).sort().forEach(function (name) {
        var v = resolve(aw.vars[name]);
        if (v !== undefined) {
            keep(name, v);
        }
    });
}

// A request that got no answer never reached its tests: it failed.
if (cv.has("aw.pending")) {
    cv.set("aw.failed", "1");
}

// unsendable says why this step cannot be sent, or returns "".
function unsendable() {
    var missing = aw.needs.filter(function (name) { return !cv.has("aw.json." + name); });
    aw.env.forEach(function (name) {
        if (!pm.variables.get("env." + name)) {
            missing.push("env." + name);
        }
    });
    if (missing.length > 0) {
        return "no value for " + missing.join(", ");
    }
    for (var i = 0; i < aw.paths.length; i++) {
        var p = aw.paths[i];
        var text = p.value === null ? "" : asText(resolve(p.value));
        if (text === "") {
            return "no value for the path variable " + p.name;
        }
        if (p.alone && (text === "." || text === "..")) {
            return "a path segment may not be " + text;
        }
    }
    return "";
}

if (!aw.always && cv.has("aw.failed")) {
    pm.execution.skipRequest();
} else {
    var why = unsendable();
    if (why) {
        // Cleanup may well have nothing to clean, so it stays silent.
        if (!aw.always) {
            fail("[Not sent] " + why, why);
        }
        pm.execution.skipRequest();
    } else {
        aw.env.forEach(function (name) {
            cv.set("aw.url.env." + name, encodeURIComponent(pm.variables.get("env." + name)));
        });
        (aw.generate || []).forEach(function (g) {
            cv.set(g.name, String(generate(g.kind)));
        });
        cv.set("aw.pending", aw.id);
    }
}
