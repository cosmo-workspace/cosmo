import type { FullResult, Reporter, TestCase, TestResult, TestStep } from "@playwright/test/reporter";
import { readFileSync, readdirSync } from "node:fs";
import path from "node:path";
import { parse } from "yaml";

// A test of a known issue (test.fail()) passes when it fails, for any reason: a broken fixture or
// a wrong locator would pass too. This reporter fails the run unless the test failed at the expectation
// marked with "known_issue: true" in its case (testcases/*.yaml): the first failed check.* of the test
// must be that one.

const CHECKS = ["ui", "cluster", "access"];
const casesDir = path.join(__dirname, "..", "testcases");

type At = { step: string; index: number };

/** ID -> the expectation marked with "known_issue: true" */
function markedExpectations(): Map<string, At> {
  const marked = new Map<string, At>();
  for (const name of readdirSync(casesDir).filter((f) => f.endsWith(".yaml") && f !== "common.yaml")) {
    const area = parse(readFileSync(path.join(casesDir, name), "utf-8"));
    for (const c of area?.cases ?? []) {
      (c.steps ?? []).forEach((s: any, n: number) =>
        (s.expect ?? []).forEach((e: any, index: number) => {
          if (e?.known_issue === true) marked.set(c.id, { step: String(n + 1), index });
        })
      );
    }
  }
  return marked;
}

/** the first failed check of the result: the step "1", "2", ... and the index of the check in the step */
function firstFailedCheck(result: TestResult): At | undefined {
  for (const step of result.steps.filter((s) => /^\d+$/.test(s.title))) {
    const checks = step.steps.filter((s: TestStep) => CHECKS.includes(s.title));
    const index = checks.findIndex((c) => c.error);
    if (index !== -1) return { step: step.title, index };
  }
  return undefined;
}

const show = (at?: At) => (at ? `at step ${at.step}, check ${at.index + 1}` : "outside the checks");

export default class KnownIssueReporter implements Reporter {
  private marked = markedExpectations();
  private errors: string[] = [];

  onTestEnd(test: TestCase, result: TestResult) {
    // only the tests that failed as expected (a test of a known issue that passes is reported by Playwright)
    if (test.expectedStatus !== "failed" || result.status !== "failed") return;
    const id = test.title.match(/^([A-Z][A-Z0-9]*-\d+) /)?.[1];
    const expected = id ? this.marked.get(id) : undefined;
    const actual = firstFailedCheck(result);
    if (!expected) {
      this.errors.push(`${test.title}: no expectation of the case has "known_issue: true"`);
    } else if (!actual || actual.step !== expected.step || actual.index !== expected.index) {
      this.errors.push(
        `${test.title}: failed ${show(actual)}, but the known issue is ${show(expected)}, so ` +
          `it failed for another reason${result.error?.message ? `: ${result.error.message.split("\n")[0]}` : ""}`
      );
    }
  }

  async onEnd(_result: FullResult) {
    if (!this.errors.length) return;
    for (const e of this.errors) console.error(`known issue: ${e}`);
    return { status: "failed" as const };
  }

  printsToStdio() {
    return false;
  }
}
