// The structure of the E2E test cases (e2e/testcases/*.yaml) in the vitest tests
// of the cases with the status "vitest", the same as e2e/lib/check.ts:
//
//   await step("2", async () => {
//     ...
//     await check.ui(() => expect(port).toHaveAccessibleDescription("Max 65535"));
//   });
//
// vitest has no steps in its results, so they only run the body.
// `make check` in e2e compares the steps and the checks with the cases.

/** a step of the case, named with its number */
export const step = async <T>(
  _number: string,
  body: () => T | Promise<T>
): Promise<T> => body();

const kind =
  () =>
  async <T>(body: () => T | Promise<T>): Promise<T> =>
    body();

export const check = {
  /** an expectation of what the dashboard shows */
  ui: kind(),
  /** an expectation of the resources in the cluster */
  cluster: kind(),
  /** an expectation of what a user can reach */
  access: kind(),
};
