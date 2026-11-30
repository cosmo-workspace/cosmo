import { test } from "@playwright/test";

// The structure of the test cases (testcases/*.yaml) in the tests.
//
// A test has a step for each step of its case, named with the number of the step:
//
//   await test.step("2", async () => {
//     ...
//     await check.ui(() => expectStatus(page, ws.name, "Stopped"));
//     await check.cluster(() => waitStopped(ws));
//   });
//
// and checks each expectation of the step in check.ui(), check.cluster() or
// check.access(), in the order of the case. The text is written only in the case.
// `make check` compares the steps and the checks with the cases, and
// `make cases` shows the results of the steps and the checks.

type Kind = "ui" | "cluster" | "access";

const kind =
  (name: Kind) =>
  <T>(body: () => T | Promise<T>): Promise<T> =>
    test.step(name, async () => body());

export const check = {
  /** an expectation of what the dashboard shows */
  ui: kind("ui"),
  /** an expectation of the resources in the cluster, read with kubectl or cosmoctl */
  cluster: kind("cluster"),
  /** an expectation of what a user can reach: signing in, and the URLs of the workspaces */
  access: kind("access"),
};
