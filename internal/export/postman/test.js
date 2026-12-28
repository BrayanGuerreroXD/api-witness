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

function isDate(text) {
    var date = new Date(text + "T00:00:00Z");
    return !isNaN(date.getTime()) && date.toISOString().slice(0, 10) === text;
}

// hasType judges a neutral type as the runner does.
function hasType(v, type) {
    var object = v !== null && typeof v === "object" && !Array.isArray(v);
    var of = /^(array|map)<(.*)>$/.exec(type);
    if (of) {
        var items = of[1] === "array" ? Array.isArray(v) && v : object && Object.keys(v).map(function (k) { return v[k]; });
        return !!items && items.every(function (item) { return hasType(item, of[2]); });
    }
    if (type === "object" || type.indexOf("ref:") === 0) {
        return object;
    }
    var text = typeof v === "string";
    switch (type) {
        case "unknown": return true;
        case "array": return Array.isArray(v);
        case "map": return object;
        case "string":
        case "binary": return text;
        case "integer": return Number.isInteger(v);
        case "number": return typeof v === "number";
        case "boolean": return typeof v === "boolean";
        case "uuid": return text && /^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/i.test(v);
        case "date": return text && isDate(v);
        case "datetime":
            var parts = /^(\d{4}-\d\d-\d\d)T([01]\d|2[0-3]):[0-5]\d:[0-5]\d(\.\d+)?(Z|[+-]\d\d:\d\d)?$/.exec(v);
            return text && !!parts && isDate(parts[1]);
        default: return false;
    }
}

// header joins the values of a header, or reports that it is absent.
function header(name) {
    var values = pm.response.headers.all().filter(function (h) {
        return h.key.toLowerCase() === name.toLowerCase();
    }).map(function (h) { return h.value; });
    return values.length > 0 ? values.join(", ") : missingValue;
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
        found = header(c.header);
    } else {
        var body = parsedBody();
        pm.expect(body !== missingValue, "the body is JSON").to.equal(true);
        found = lookup(body, c.path);
    }
    if (c.exists !== undefined) {
        pm.expect(found !== missingValue, c.exists ? "it exists" : "it does not exist").to.equal(c.exists);
    }
    if (c.type) {
        pm.expect(found !== missingValue && hasType(found, c.type), "type " + c.type).to.equal(true);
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
        if (e.from === "status") {
            found = pm.response.code;
        } else if (e.from === "header") {
            found = header(e.header) || missingValue;
        } else if (e.from === "body") {
            var body = parsedBody();
            if (body !== missingValue) {
                found = lookup(body, e.path);
            }
        }
        if (found === missingValue || found === null) {
            fail("extract " + e.name + " from " + e.source, "the response has no value there");
        } else {
            keep(e.name, found);
        }
    });
}
