#!/usr/bin/env bun
// The E2E test cases in testcases/*.yaml.
//
//   bun hack/testcases.mjs check        check the cases, and the tests against the cases
//   bun hack/testcases.mjs html [file]  write the cases as a web page (default: reports/testcases.html)
//   bun hack/testcases.mjs hashes       print the hashes of the cases, for the "source" of the translations
//
// check:
// - The files follow testcases/schema.json, the IDs are unique, and start with the area of the file.
// - The named preconditions are defined in common.yaml.
// - Every test title starts with an ID of a case.
// - The cases with the status "done" have a Playwright test,
//   the cases with the status "vitest" have a vitest test of the UI,
//   the cases with the status "known-issue" have either of them
//   (a vitest test of a known issue is marked with "it.fails"), and
//   the cases with other statuses have no test.
// - The tests follow their cases (see lib/check.ts): a test has the steps "1", "2", ... of its case
//   (test.step() or step() of vitest), and each step checks the expectations of the step of the case
//   with check.ui(), check.cluster() and check.access(), in the same order.
//   The source of the tests is scanned for them, so their names are string literals.
//
// html:
// - The page has the cases, the rules and the environment, with search and filters.
// - The last result of each case is shown, from the results of the Playwright tests
//   (reports/results/*.json, written by each run) and of the vitest tests (reports/vitest.json).
// - A translation in testcases/<lang>/ (not committed) is shown with a switch of the language.
//   A translated case has the hash of the case it was made from ("source"), to find the old translations.
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { existsSync, mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from "node:fs";
import path from "node:path";
import { parse } from "yaml";

const dir = path.join(path.dirname(new URL(import.meta.url).pathname), "..");
const casesDir = path.join(dir, "testcases");
const reportsDir = path.join(dir, "reports");
const uiTestDir = path.join(dir, "..", "web", "dashboard-ui", "src", "__tests__");

const PRIORITIES = ["P1", "P2", "P3"];
const STATUSES = ["todo", "done", "known-issue", "vitest", "skip"];
const CHECKS = ["ui", "cluster", "access"];
const NAME = /^[a-z0-9]+(-[a-z0-9]+)*$/;
const LANGS = ["ja"];

const errors = [];
const warnings = [];

//--------------------------------------------------
// load and validate
//--------------------------------------------------
const readYaml = (file) => {
  try {
    return parse(readFileSync(file, "utf-8"));
  } catch (e) {
    errors.push(`${rel(file)}: ${e.message}`);
    return undefined;
  }
};
const rel = (file) => path.relative(dir, file);
const isText = (v) => typeof v === "string" && v.trim() !== "";
const hash = (v) => createHash("sha256").update(JSON.stringify(v)).digest("hex").slice(0, 12);

function unknownKeys(obj, allowed, where) {
  for (const k of Object.keys(obj)) if (!allowed.includes(k)) errors.push(`${where}: unknown field "${k}"`);
}

/** the kind of an expectation: ui, cluster or access */
const kindOf = (e) => Object.keys(e).find((k) => CHECKS.includes(k));

/** the expectations of the case that fail because of its known issue: [{ step: "2", index: 0 }] */
const knownIssueAt = (c) =>
  (c.steps ?? []).flatMap((s, n) =>
    (s.expect ?? []).flatMap((e, j) => (e?.known_issue === true ? [{ step: String(n + 1), index: j }] : []))
  );

function loadCommon() {
  const file = path.join(casesDir, "common.yaml");
  const common = readYaml(file) ?? {};
  const where = rel(file);
  unknownKeys(common, ["title", "conventions", "priorities", "statuses", "checks", "policy", "environment", "preconditions", "out_of_scope"], where);
  for (const k of ["title"]) if (!isText(common[k])) errors.push(`${where}: "${k}" is required`);
  for (const [k, keys] of [["priorities", PRIORITIES], ["statuses", STATUSES], ["checks", CHECKS]]) {
    for (const key of keys) if (!isText(common[k]?.[key])) errors.push(`${where}: "${k}.${key}" is required`);
  }
  for (const name of Object.keys(common.preconditions ?? {})) {
    if (!NAME.test(name)) errors.push(`${where}: the name of a precondition is not kebab-case: "${name}"`);
    if (!isText(common.preconditions[name])) errors.push(`${where}: the precondition "${name}" has no text`);
  }
  return common;
}

function loadAreas(common) {
  const areas = [];
  const ids = new Set();
  for (const name of readdirSync(casesDir).filter((f) => f.endsWith(".yaml") && f !== "common.yaml").sort()) {
    const file = path.join(casesDir, name);
    const area = readYaml(file);
    if (!area) continue;
    const where = rel(file);
    unknownKeys(area, ["area", "title", "description", "cases"], where);
    if (!/^[A-Z][A-Z0-9]*$/.test(area.area ?? "")) errors.push(`${where}: "area" is not like NET`);
    else if (`${area.area.toLowerCase()}.yaml` !== name) errors.push(`${where}: the file of the area ${area.area} is ${area.area.toLowerCase()}.yaml`);
    if (!isText(area.title)) errors.push(`${where}: "title" is required`);
    if (!Array.isArray(area.cases)) {
      errors.push(`${where}: "cases" is required`);
      area.cases = [];
    }
    for (const c of area.cases) {
      validateCase(c, area, `${where}: ${c?.id ?? "a case without an ID"}`, common);
      if (ids.has(c.id)) errors.push(`${where}: duplicate ID ${c.id}`);
      ids.add(c.id);
    }
    areas.push({ ...area, file: where });
  }
  return areas;
}

function validateCase(c, area, where, common) {
  if (typeof c !== "object" || c === null) return errors.push(`${where}: not a case`);
  unknownKeys(c, ["id", "title", "priority", "status", "install", "preconditions", "steps", "known_issue", "notes"], where);
  if (!/^[A-Z][A-Z0-9]*-\d{2,}$/.test(c.id ?? "")) errors.push(`${where}: the ID is not like NET-01`);
  else if (!c.id.startsWith(`${area.area}-`)) errors.push(`${where}: the ID is not of the area ${area.area}`);
  if (!isText(c.title)) errors.push(`${where}: "title" is required`);
  if (!PRIORITIES.includes(c.priority)) errors.push(`${where}: "priority" is one of ${PRIORITIES.join(", ")}`);
  if (!STATUSES.includes(c.status)) errors.push(`${where}: "status" is one of ${STATUSES.join(", ")}`);
  if (c.status === "known-issue" && !isText(c.known_issue)) errors.push(`${where}: "known_issue" is required for the status known-issue`);
  if (c.status !== "known-issue" && c.known_issue !== undefined) errors.push(`${where}: "known_issue" is only for the status known-issue`);
  if (c.status === "skip" && !isText(c.notes)) errors.push(`${where}: "notes" with the reason is required for the status skip`);
  for (const p of c.preconditions ?? []) {
    if (!isText(p)) errors.push(`${where}: a precondition is empty`);
    else if (NAME.test(p) && !(p in (common.preconditions ?? {}))) errors.push(`${where}: the precondition "${p}" is not in common.yaml`);
  }
  if (!Array.isArray(c.steps) || c.steps.length === 0) return errors.push(`${where}: "steps" is required`);
  c.steps.forEach((s, i) => {
    const at = `${where} step ${i + 1}`;
    if (typeof s !== "object" || s === null) return errors.push(`${at}: not a step`);
    unknownKeys(s, ["do", "expect"], at);
    if (!isText(s.do)) errors.push(`${at}: "do" is required`);
    for (const e of s.expect ?? []) {
      const keys = typeof e === "object" && e !== null ? Object.keys(e) : [];
      const kinds = keys.filter((k) => CHECKS.includes(k));
      if (kinds.length !== 1 || !isText(e[kinds[0]])) {
        errors.push(`${at}: an expectation is one of ${CHECKS.map((k) => `"${k}: <text>"`).join(", ")}`);
      }
      unknownKeys(e ?? {}, [...CHECKS, "known_issue"], at);
      if (e?.known_issue !== undefined && e.known_issue !== true) errors.push(`${at}: "known_issue" of an expectation is true`);
    }
  });
  if (!c.steps.some((s) => s.expect?.length)) errors.push(`${where}: no step has "expect"`);
  const marked = knownIssueAt(c);
  if (marked.length > 1) errors.push(`${where}: more than one expectation has "known_issue: true"`);
  if (marked.length && c.status !== "known-issue") errors.push(`${where}: "known_issue: true" is only for the status known-issue`);
}

//--------------------------------------------------
// the tests
//--------------------------------------------------
/** ID -> { title, file, line, project }, of the Playwright tests */
function playwrightTests() {
  let out;
  try {
    out = execFileSync("bun", ["run", "playwright", "test", "--list", "--reporter=json"], { cwd: dir, encoding: "utf-8", stdio: ["ignore", "pipe", "pipe"] });
  } catch (e) {
    // e.g. a syntax error in a test: the errors are in the report
    out = e.stdout;
  }
  let json;
  try {
    json = JSON.parse(out);
  } catch {
    errors.push("cannot list the Playwright tests (bun run playwright test --list)");
    return new Map();
  }
  for (const e of json.errors ?? []) errors.push(`cannot list the Playwright tests: ${e.message}`);
  const tests = new Map();
  const walk = (suite) => {
    for (const spec of suite.specs ?? []) {
      const id = spec.title.match(/^([A-Z0-9]+-\d+) /)?.[1];
      if (!id) {
        errors.push(`the test title does not start with an ID: "${spec.title}"`);
        continue;
      }
      if (tests.has(id)) errors.push(`more than one test has the ID: ${id}`);
      tests.set(id, { title: spec.title, file: path.join("tests", spec.file), line: spec.line, project: spec.tests?.[0]?.projectName });
    }
    for (const s of suite.suites ?? []) walk(s);
  };
  json.suites.forEach(walk);
  return tests;
}

/** ID -> { title, file, fails }, of the vitest tests */
function vitestTests() {
  const tests = new Map();
  for (const file of listFiles(uiTestDir).filter((f) => /\.(spec|test)\.tsx?$/.test(f))) {
    // the tokens, so that the tests in comments are not found
    for (const t of findTests(tokenize(readFileSync(file, "utf-8")))) {
      const where = path.relative(path.join(dir, ".."), file);
      if (tests.has(t.id)) errors.push(`more than one vitest test has the ID: ${t.id}`);
      tests.set(t.id, { title: t.title, file: where, path: file, fails: t.modifiers.includes("fails") });
    }
  }
  return tests;
}

function listFiles(d) {
  if (!existsSync(d)) return [];
  return readdirSync(d).flatMap((name) => {
    const p = path.join(d, name);
    return statSync(p).isDirectory() ? listFiles(p) : [p];
  });
}

//--------------------------------------------------
// the structure of the tests: steps and checks
//--------------------------------------------------
const KEYWORDS_BEFORE_STRING = new Set(["from", "import", "export", "default", "as", "extends", "instanceof"]);
const KEYWORDS_BEFORE_REGEX = new Set(["return", "typeof", "case", "do", "else", "in", "of", "new", "delete", "void", "throw", "await", "yield"]);

/**
 * split the source of JavaScript or TypeScript into tokens: identifiers, string literals and punctuation.
 * Comments, regular expressions and numbers are skipped, and a template literal is a string.
 * It is enough to find the calls like `test.step("1", ...)`, not to parse the language.
 */
function tokenize(src) {
  const tokens = [];
  let i = 0;
  const prev = () => tokens[tokens.length - 1];
  const regexAllowed = () => {
    const p = prev();
    if (!p) return true;
    if (p.t === "id") return KEYWORDS_BEFORE_REGEX.has(p.v);
    if (p.t === "str") return false;
    // "<" before "/" is a closing tag of JSX (</h1>), not a regular expression
    return !")]}<".includes(p.v);
  };
  /**
   * whether a quote starts a string. After an identifier or a number (not a keyword like `return` or `from`),
   * or after ")", "]" or "}", it cannot in JavaScript (or very rarely), so it is in the text of JSX.
   */
  const quoteStartsString = () => {
    const p = prev();
    if (p?.t === "p" && ")]}".includes(p.v)) return false; // e.g. <p>{name}'s</p>
    if (!p || (p.t !== "id" && p.t !== "num")) return true;
    return p.t === "id" && (KEYWORDS_BEFORE_REGEX.has(p.v) || KEYWORDS_BEFORE_STRING.has(p.v));
  };
  /** skip a template literal from its backquote, and return its text */
  const template = () => {
    let text = "";
    i++;
    while (i < src.length && src[i] !== "`") {
      if (src[i] === "\\") {
        text += src[i + 1];
        i += 2;
      } else if (src[i] === "$" && src[i + 1] === "{") {
        i += 2;
        let depth = 1;
        while (i < src.length && depth > 0) {
          const c = src[i];
          if (c === "`") template();
          else if (c === "'" || c === '"') quoted();
          else {
            if (c === "{") depth++;
            if (c === "}") depth--;
            i++;
          }
        }
        text += "${}";
      } else text += src[i++];
    }
    i++;
    return text;
  };
  const quoted = () => {
    const q = src[i++];
    let text = "";
    while (i < src.length && src[i] !== q) {
      if (src[i] === "\\") {
        text += src[i + 1];
        i += 2;
      } else text += src[i++];
    }
    i++;
    return text;
  };
  while (i < src.length) {
    const c = src[i];
    if (/\s/.test(c)) i++;
    else if (src.startsWith("//", i)) i = src.indexOf("\n", i) === -1 ? src.length : src.indexOf("\n", i);
    else if (src.startsWith("/*", i)) i = src.indexOf("*/", i + 2) + 2;
    else if ((c === "'" || c === '"') && quoteStartsString()) tokens.push({ t: "str", v: quoted() });
    else if (c === "'" || c === '"') i++; // in the text of JSX, e.g. <p>Don't</p>
    else if (c === "`") tokens.push({ t: "str", v: template() });
    else if (c === "/" && regexAllowed()) {
      i++;
      let inClass = false;
      while (i < src.length && (inClass || src[i] !== "/")) {
        if (src[i] === "\\") i++;
        else if (src[i] === "[") inClass = true;
        else if (src[i] === "]") inClass = false;
        i++;
      }
      i++;
      while (/[a-z]/i.test(src[i] ?? "")) i++;
      tokens.push({ t: "regex", v: "" });
    } else if (/[A-Za-z_$]/.test(c)) {
      const m = /^[\w$]+/.exec(src.slice(i, i + 100));
      tokens.push({ t: "id", v: m[0] });
      i += m[0].length;
    } else if (/[0-9]/.test(c)) {
      const m = /^[\w.]+/.exec(src.slice(i, i + 100));
      tokens.push({ t: "num", v: m[0] });
      i += m[0].length;
    } else tokens.push({ t: "p", v: src[i++] });
  }
  return tokens;
}

/**
 * ID -> the steps of the test of the case, in the source file: [{ name, kinds: ["ui", ...] }].
 * The errors of the structure are added to `errors` with the place.
 */
/** the index of the closing parenthesis of each opening one */
function closingParens(tokens) {
  const close = new Map();
  const stack = [];
  tokens.forEach((tok, i) => {
    if (tok.t !== "p") return;
    if (tok.v === "(") stack.push(i);
    if (tok.v === ")") close.set(stack.pop(), i);
  });
  return close;
}

/**
 * the tests whose titles start with an ID: test("ID ...", ...), test.fail("ID ...", ...), it.fails("ID ...", ...).
 * [{ id, title, modifiers: ["fails"], from, to }], where from and to are the indexes of the parentheses of the call.
 */
function findTests(tokens, close = closingParens(tokens)) {
  const is = (i, t, v) => tokens[i]?.t === t && (v === undefined || tokens[i].v === v);
  const tests = [];
  tokens.forEach((tok, i) => {
    if (tok.t !== "id" || (tok.v !== "test" && tok.v !== "it") || is(i - 1, "p", ".")) return;
    const modifiers = [];
    let j = i + 1;
    while (is(j, "p", ".") && is(j + 1, "id")) {
      modifiers.push(tokens[j + 1].v);
      j += 2;
    }
    const title = is(j, "p", "(") && is(j + 1, "str") ? tokens[j + 1].v : "";
    const id = title.match(/^([A-Z][A-Z0-9]*-\d+) /)?.[1];
    if (id) tests.push({ id, title, modifiers, from: j, to: close.get(j) });
  });
  return tests;
}

function testStructures(file) {
  const tokens = tokenize(readFileSync(file, "utf-8"));
  const close = closingParens(tokens);
  const is = (i, t, v) => tokens[i]?.t === t && (v === undefined || tokens[i].v === v);
  const afterDot = (i) => is(i - 1, "p", ".");

  const tests = findTests(tokens, close);
  const steps = [];
  const checks = [];
  tokens.forEach((tok, i) => {
    if (tok.t !== "id" || afterDot(i)) return;
    if (tok.v === "test") {
      // test.step("1", ...)
      if (tok.v === "test" && is(i + 1, "p", ".") && is(i + 2, "id", "step") && is(i + 3, "p", "(") && is(i + 4, "str")) {
        steps.push({ name: tokens[i + 4].v, from: i + 3, to: close.get(i + 3) });
      }
    }
    // step("1", ...) of vitest
    if (tok.v === "step" && is(i + 1, "p", "(") && is(i + 2, "str")) {
      steps.push({ name: tokens[i + 2].v, from: i + 1, to: close.get(i + 1) });
    }
    // check.ui(...)
    if (tok.v === "check" && is(i + 1, "p", ".") && is(i + 2, "id") && is(i + 3, "p", "(")) {
      checks.push({ kind: tokens[i + 2].v, at: i });
    }
  });

  const where = rel(file);
  const result = new Map();
  for (const t of tests) {
    const inside = (x) => x.from > t.from && x.from < t.to;
    const ss = steps.filter(inside);
    for (const s of ss) {
      if (ss.some((o) => o !== s && s.from > o.from && s.from < o.to)) errors.push(`${where}: ${t.id}: the step "${s.name}" is in another step`);
    }
    ss.forEach((s, n) => {
      if (s.name !== String(n + 1)) errors.push(`${where}: ${t.id}: the steps are not named "1", "2", ...: "${s.name}"`);
    });
    const structure = ss.map((s) => ({ name: s.name, kinds: [] }));
    for (const c of checks.filter((c) => c.at > t.from && c.at < t.to)) {
      if (!CHECKS.includes(c.kind)) {
        errors.push(`${where}: ${t.id}: unknown check "check.${c.kind}"`);
        continue;
      }
      const n = ss.findIndex((s) => c.at > s.from && c.at < s.to);
      if (n === -1) errors.push(`${where}: ${t.id}: "check.${c.kind}" is not in a step`);
      else structure[n].kinds.push(c.kind);
    }
    // test.fail("ID ...", ...), it.fails(...), or test.fail(...) in the body
    const fails =
      t.modifiers.some((m) => m === "fail" || m === "fails") ||
      tokens.some((tok, i) => i > t.from && i < t.to && tok.v === "test" && is(i + 1, "p", ".") && is(i + 2, "id", "fail") && is(i + 3, "p", "("));
    result.set(t.id, { steps: structure, fails });
  }
  return result;
}

/** compare the steps and the checks of the test with its case */
function checkStructure(c, found, where) {
  if (!found) return errors.push(`${c.id}: the test is not found in ${where}`);
  // a test of a known issue fails at the expectation marked in the case (`make test` verifies it with the results)
  if (found.fails && knownIssueAt(c).length !== 1) {
    errors.push(`${c.id}: the test in ${where} is marked to fail, so one expectation of the case has "known_issue: true"`);
  }
  if (!found.fails && knownIssueAt(c).length) {
    errors.push(`${c.id}: the case has "known_issue: true", but the test in ${where} is not marked to fail`);
  }
  const structure = found.steps;
  if (structure.length !== c.steps.length) {
    return errors.push(`${c.id}: the case has ${c.steps.length} steps, but the test in ${where} has ${structure.length} (test.step("1"), ...)`);
  }
  c.steps.forEach((s, n) => {
    const expected = (s.expect ?? []).map(kindOf);
    const actual = structure[n].kinds;
    if (expected.join() !== actual.join()) {
      errors.push(
        `${c.id} step ${n + 1}: the case expects [${expected.join(", ")}], but the test in ${where} checks [${actual.join(", ")}]`
      );
    }
  });
}

function checkTests(cases, pw, vt) {
  for (const id of pw.keys()) if (!cases.has(id)) errors.push(`the ID of the test is not in the cases: "${pw.get(id).title}"`);
  for (const [id, t] of vt) if (!cases.has(id)) errors.push(`the ID of the vitest test is not in the cases: ${id} in ${t.file}`);
  for (const [id, c] of cases) {
    const hasPw = pw.has(id);
    const v = vt.get(id);
    switch (c.status) {
      case "done":
        if (!hasPw) errors.push(`${id} is "done", but has no Playwright test`);
        if (v) errors.push(`${id} is "done", but has a vitest test`);
        break;
      case "vitest":
        if (!v) errors.push(`${id} is "vitest", but has no vitest test`);
        else if (v.fails) errors.push(`${id} is "vitest", but its vitest test is marked with "it.fails"`);
        if (hasPw) errors.push(`${id} is "vitest", but has a Playwright test`);
        break;
      case "known-issue":
        if (hasPw === !!v) errors.push(`${id} is "known-issue", and needs either a Playwright test or a vitest test`);
        else if (v && !v.fails) errors.push(`${id} is "known-issue", but its vitest test is not marked with "it.fails"`);
        break;
      default:
        if (hasPw || v) errors.push(`${id} is "${c.status}", but has a test`);
    }
  }
}

//--------------------------------------------------
// translations
//--------------------------------------------------
/** the translation of the cases: { common, areas: { NET: {title, description} }, cases: { ID: {...} }, stale: [] } */
function loadTranslation(lang, common, areas) {
  const d = path.join(casesDir, lang);
  if (!existsSync(d)) return undefined;
  const t = { common: undefined, areas: {}, cases: {}, stale: [] };
  const commonFile = path.join(d, "common.yaml");
  if (existsSync(commonFile)) {
    const c = readYaml(commonFile);
    if (String(c?.source) !== hash(common)) t.stale.push("common");
    t.common = c;
  }
  for (const area of areas) {
    const file = path.join(d, `${area.area.toLowerCase()}.yaml`);
    if (!existsSync(file)) continue;
    const a = readYaml(file) ?? {};
    if (String(a.source) !== hash({ title: area.title, description: area.description })) t.stale.push(area.area);
    t.areas[area.area] = { title: a.title, description: a.description };
    for (const c of area.cases) {
      const tc = a.cases?.[c.id];
      if (!tc) {
        t.stale.push(c.id);
        continue;
      }
      // a hash of only digits is a number in YAML
      if (String(tc.source) !== hash(c)) t.stale.push(c.id);
      t.cases[c.id] = tc;
    }
  }
  return t;
}

//--------------------------------------------------
// results
//--------------------------------------------------
const stripAnsi = (s) => s.replace(/\u001b\[[0-9;]*m/g, "");
// the responses of whoami in the errors have the request headers: the session cookies are not shown
const redact = (s) => s.replace(/^([\s+-]*)(Cookie|Set-Cookie|Authorization)(:\s*).*$/gim, "$1$2$3(redacted)");

/** ID -> the last result of its Playwright test */
function playwrightResults() {
  const d = path.join(reportsDir, "results");
  const results = new Map();
  if (!existsSync(d)) return results;
  for (const name of readdirSync(d).filter((f) => f.endsWith(".json"))) {
    let json;
    try {
      json = JSON.parse(readFileSync(path.join(d, name), "utf-8"));
    } catch {
      warnings.push(`cannot read the results: ${name}`);
      continue;
    }
    const walk = (suite) => {
      for (const spec of suite.specs ?? []) {
        const id = spec.title.match(/^([A-Z0-9]+-\d+) /)?.[1];
        for (const t of spec.tests ?? []) {
          const last = t.results?.[t.results.length - 1];
          if (!id || !last || t.status === "skipped") continue;
          const r = {
            outcome: t.status === "expected" ? (t.expectedStatus === "failed" ? "expected-failure" : "passed") : t.status === "flaky" ? "flaky" : "failed",
            startTime: last.startTime,
            duration: last.duration,
            retries: t.results.length - 1,
            install: name.replace(/-\d+\.json$/, ""),
            error: last.error?.message ? redact(stripAnsi(last.error.message)).split("\n").slice(0, 12).join("\n") : undefined,
            // the steps "1", "2", ... and their checks (lib/check.ts)
            steps: (last.steps ?? [])
              .filter((st) => /^\d+$/.test(st.title))
              .map((st) => ({
                name: st.title,
                duration: st.duration,
                failed: !!st.error,
                checks: (st.steps ?? []).filter((c) => CHECKS.includes(c.title)).map((c) => ({ kind: c.title, failed: !!c.error })),
              })),
          };
          const prev = results.get(id);
          if (!prev || prev.startTime < r.startTime) results.set(id, r);
        }
      }
      for (const s of suite.suites ?? []) walk(s);
    };
    (json.suites ?? []).forEach(walk);
  }
  return results;
}

/** ID -> the result of its vitest test, from the JSON reporter of vitest */
function vitestResults() {
  const file = path.join(reportsDir, "vitest.json");
  const results = new Map();
  if (!existsSync(file)) return results;
  const json = JSON.parse(readFileSync(file, "utf-8"));
  for (const f of json.testResults ?? []) {
    for (const a of f.assertionResults ?? []) {
      const id = a.title?.match(/^([A-Z0-9]+-\d+) /)?.[1];
      if (!id) continue;
      results.set(id, {
        outcome: a.status === "passed" ? "passed" : a.status === "failed" ? "failed" : "skipped",
        startTime: new Date(json.startTime ?? 0).toISOString(),
        duration: a.duration,
        retries: 0,
        install: "vitest",
        error: a.failureMessages?.length ? redact(stripAnsi(a.failureMessages.join("\n"))).split("\n").slice(0, 12).join("\n") : undefined,
      });
    }
  }
  return results;
}

//--------------------------------------------------
// main
//--------------------------------------------------
const [command = "check", outArg] = process.argv.slice(2);
const common = loadCommon();
const areas = loadAreas(common);
const cases = new Map(areas.flatMap((a) => a.cases.map((c) => [c.id, c])));
const areaNames = new Set(areas.map((a) => a.area));
const pw = playwrightTests();
if (errors.some((e) => e.startsWith("cannot list the Playwright tests"))) {
  // the other errors would only say that the tests are missing
  for (const e of errors) console.error(`error: ${e}`);
  process.exit(1);
}
const vt = vitestTests();
checkTests(cases, pw, vt);
{
  const structures = new Map();
  const structuresOf = (file) => {
    if (!structures.has(file)) structures.set(file, testStructures(file));
    return structures.get(file);
  };
  for (const [id, c] of cases) {
    const t = pw.get(id) ?? vt.get(id);
    if (!t) continue;
    const file = t.path ?? path.join(dir, t.file);
    checkStructure(c, structuresOf(file).get(id), rel(file));
  }
}
const translations = Object.fromEntries(
  LANGS.map((lang) => [lang, loadTranslation(lang, common, areas)]).filter(([, t]) => t)
);
for (const [lang, t] of Object.entries(translations)) {
  if (t.stale.length) warnings.push(`the translation (${lang}) is missing or old: ${t.stale.join(", ")}`);
}

if (command === "hashes") {
  // printed even with errors in other cases, to translate a case while others are changed
  console.log(`common: ${hash(common)}`);
  for (const a of areas) {
    console.log(`${a.area}: ${hash({ title: a.title, description: a.description })}`);
    for (const c of a.cases) console.log(`  ${c.id}: ${hash(c)}`);
  }
  process.exit(0);
}

for (const w of warnings) console.warn(`warning: ${w}`);
if (errors.length) {
  for (const e of errors) console.error(`error: ${e}`);
  process.exit(1);
}

if (command === "check") {
  const count = (s) => [...cases.values()].filter((c) => c.status === s).length;
  console.log(
    `${cases.size} cases in ${areas.length} areas (${[...areaNames].join(", ")}) match the tests: ` +
      STATUSES.map((s) => `${count(s)} ${s}`).join(", ")
  );
} else if (command === "html") {
  const results = new Map([...vitestResults(), ...playwrightResults()]);
  const data = {
    generated: new Date().toISOString(),
    common,
    areas: areas.map((a) => ({
      area: a.area,
      title: a.title,
      description: a.description,
      file: a.file,
      cases: a.cases.map((c) => ({
        ...c,
        test: pw.get(c.id) ?? vt.get(c.id),
        result: results.get(c.id),
      })),
    })),
    translations,
  };
  const out = path.resolve(outArg ?? path.join(reportsDir, "testcases.html"));
  mkdirSync(path.dirname(out), { recursive: true });
  const template = readFileSync(path.join(dir, "hack", "testcases.html"), "utf-8");
  // "<" is escaped, so that the text cannot close the script element
  writeFileSync(out, template.replace("/*DATA*/null", () => JSON.stringify(data).replace(/</g, "\\u003c")));
  console.log(`wrote ${path.relative(process.cwd(), out)}`);
} else {
  console.error(`unknown command: ${command} (check, html or hashes)`);
  process.exit(2);
}
