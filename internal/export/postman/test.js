var missingValue = {};

function parsedBody() {
    try {
        return pm.response.json();
    } catch (e) {
        return missingValue;
    }
}

function lookup(body, path) {
    for (var i = 0; i < path.length; i++) {
        var step = path[i];
        var fits = typeof step === "number" ? Array.isArray(body) && step < body.length
            : body !== null && typeof body === "object" && !Array.isArray(body) &&
                Object.prototype.hasOwnProperty.call(body, step);
        if (!fits) {
            return missingValue;
        }
        body = body[step];
    }
    return body;
}

function same(a, b) {
    if (a === b) {
        return true;
    }
    if (a === null || b === null || typeof a !== "object" || typeof b !== "object" ||
        Array.isArray(a) !== Array.isArray(b)) {
        return false;
    }
    var keys = Object.keys(a);
    return keys.length === Object.keys(b).length && keys.every(function (key) {
        return Object.prototype.hasOwnProperty.call(b, key) && same(a[key], b[key]);
    });
}

function hasType(v, type) {
    var object = v !== null && typeof v === "object" && !Array.isArray(v);
    if (type.indexOf("array") === 0) {
        return Array.isArray(v);
    }
    if (type === "object" || type.indexOf("map") === 0 || type.indexOf("ref:") === 0) {
        return object;
    }
    switch (type) {
        case "integer": return Number.isInteger(v);
        case "number": return typeof v === "number";
        case "boolean": return typeof v === "boolean";
        case "unknown": return true;
        default: return typeof v === "string";
    }
}

function verify(c) {
    if (c.kind === "status") {
        pm.expect(pm.response.code).to.equal(c.status);
        return;
    }
    if (c.kind === "max_ms") {
        pm.expect(pm.response.responseTime).to.be.at.most(c.max);
        return;
    }
    var found;
    if (c.kind === "header") {
        found = pm.response.headers.has(c.header) ? pm.response.headers.get(c.header) : missingValue;
    } else {
        var body = parsedBody();
        pm.expect(body !== missingValue, "the body is JSON").to.equal(true);
        found = lookup(body, c.path);
    }
    var want = c.exists !== false;
    pm.expect(found !== missingValue, want ? "it exists" : "it does not exist").to.equal(want);
    if (c.type) {
        pm.expect(hasType(found, c.type), "type " + c.type).to.equal(true);
    }
    if (c["in"]) {
        pm.expect(resolve(c["in"]).some(function (v) { return same(found, v); }), "an allowed value").to.equal(true);
    }
    if (c.hasEquals) {
        pm.expect(same(found, resolve(c.equals)), "the expected value").to.equal(true);
    }
}

cv.unset("aw.pending");

if (!pm.response || !pm.response.code) {
    // No answer: the step failed without reaching its assertions.
    cv.set("aw.failed", "1");
} else {
    aw.assert.forEach(function (c) {
        pm.test(c.name, function () {
            try {
                verify(c);
            } catch (e) {
                cv.set("aw.failed", "1");
                throw e;
            }
        });
    });

    aw.extract.forEach(function (e) {
        var found = missingValue;
        if (e.header) {
            if (pm.response.headers.has(e.header)) {
                found = pm.response.headers.get(e.header);
            }
        } else {
            var body = parsedBody();
            if (body !== missingValue) {
                found = lookup(body, e.path);
            }
        }
        if (found !== missingValue) {
            keep(e.name, found);
        }
    });
}
