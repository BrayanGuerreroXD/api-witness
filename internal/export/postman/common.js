var cv = pm.collectionVariables;

// generate makes a value as a run of ApiWitness does. Mail addresses stay under
// example.com, so that no message reaches a real person.
function generate(name) {
    if (name === "uuid") {
        return pm.variables.replaceIn("{{$guid}}");
    }
    if (name === "timestamp") {
        return Number(pm.variables.replaceIn("{{$timestamp}}"));
    }
    if (name === "randomEmail") {
        return "aw-" + pm.variables.replaceIn("{{$guid}}") + "@example.com";
    }
    if (name === "randomInt") {
        return 1 + Math.floor(Math.random() * 1000000000);
    }
    return undefined;
}

function value(ref) {
    if (ref.charAt(0) === "$") {
        return generate(ref.slice(1));
    }
    if (ref.indexOf("env.") === 0) {
        return pm.variables.get(ref);
    }
    var stored = cv.get("aw.json." + ref);
    return stored === undefined ? undefined : JSON.parse(stored);
}

function asText(v) {
    return typeof v === "string" ? v : JSON.stringify(v);
}

// resolve replaces references. A string that is one reference keeps the type.
function resolve(v) {
    if (typeof v === "string") {
        var whole = /^\{\{\s*([^{}]*?)\s*\}\}$/.exec(v);
        if (whole) {
            return value(whole[1]);
        }
        return v.replace(/\{\{\s*([^{}]*?)\s*\}\}/g, function (all, ref) { return asText(value(ref)); });
    }
    if (Array.isArray(v)) {
        return v.map(resolve);
    }
    if (v !== null && typeof v === "object") {
        var out = {};
        Object.keys(v).forEach(function (key) { out[key] = resolve(v[key]); });
        return out;
    }
    return v;
}

// keep stores a variable as text, as JSON and as the inside of a JSON string.
function keep(name, v) {
    cv.set(name, asText(v));
    cv.set("aw.json." + name, JSON.stringify(v));
    cv.set("aw.esc." + name, JSON.stringify(asText(v)).slice(1, -1));
    cv.set("aw.url." + name, encodeURIComponent(asText(v)));
}

// fail shows a failed test and stops the normal steps that follow.
function fail(name, message) {
    cv.set("aw.failed", "1");
    pm.test(name, function () { throw new Error(message); });
}

