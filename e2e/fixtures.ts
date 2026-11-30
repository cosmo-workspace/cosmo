import { Browser, BrowserContext, test as base } from "@playwright/test";
import {
  Account,
  Workspace,
  createLdapUser,
  createUser,
  createUserWithDefaultPassword,
  createWorkspace,
  deleteUser,
  deleteWorkspace,
  waitRunning,
  waitURL,
} from "./lib/cosmoctl";
import { dashboardURL, userPrefix } from "./lib/env";
import { waitRouted } from "./lib/http";
import { addLdapUser, deleteLdapUser } from "./lib/ldap";

type WorkerFixtures = {
  /** unique in a run, to name the users of a worker */
  runId: string;
  /** a user without roles: the main user of the tests */
  userA: Account;
  /** another user without roles */
  userB: Account;
  /** a user with the cosmo-admin role */
  admin: Account;
  /** an admin of the group "team" */
  groupAdmin: Account;
  /** a member of the group "team" */
  groupMember: Account;
  /** a user of the ldap auth type, who exists also in the LDAP server */
  ldapUser: Account;
  /** a user who exists only in the LDAP server */
  ldapOnlyUser: Account;
};

type TestFixtures = {
  /** create workspaces with cosmoctl. They are deleted after the test. */
  workspaces: {
    create(owner: Account, name: string, opts?: { template?: string; running?: boolean }): Promise<Workspace>;
    /** delete a workspace created by the test in another way (e.g. the dashboard) after the test */
    track(ws: Workspace): void;
  };
  /** users only for a test, e.g. to change their passwords. They are deleted after the test. */
  users: {
    /** a unique user name for the test */
    newName(suffix: string): string;
    create(suffix: string, opts?: { roles?: string[]; addons?: string[] }): Account;
    createWithDefaultPassword(suffix: string): Account;
    /** create a user of the ldap auth type, who exists also in the LDAP server */
    createLdap(suffix: string): Account;
    /** delete a user created by the test in another way (e.g. the dashboard) after the test */
    track(name: string, opts?: { ldap?: boolean }): void;
  };
  /** create a new browser context, e.g. for another user or an anonymous user */
  newContext: () => Promise<BrowserContext>;
};

type UserFixture = [
  (args: { runId: string }, use: (a: Account) => Promise<void>) => Promise<void>,
  { scope: "worker" },
];

const userFixture = (suffix: string, roles: string[] = []): UserFixture => [
  async ({ runId }, use) => {
    const user = createUser(`${userPrefix}${runId}-${suffix}`, { roles });
    await use(user);
    deleteUser(user.name);
  },
  { scope: "worker" },
];

export const test = base.extend<TestFixtures, WorkerFixtures>({
  runId: [
    async ({}, use, workerInfo) => {
      await use(`${Date.now().toString(36)}w${workerInfo.workerIndex}`);
    },
    { scope: "worker" },
  ],
  userA: userFixture("a"),
  userB: userFixture("b"),
  admin: userFixture("admin", ["cosmo-admin"]),
  groupAdmin: userFixture("gadmin", ["team-admin"]),
  groupMember: userFixture("gmember", ["team-developer"]),
  ldapUser: [
    async ({ runId }, use) => {
      const user = addLdapUser(`${userPrefix}${runId}-ldap`);
      createLdapUser(user.name);
      await use(user);
      deleteUser(user.name);
      deleteLdapUser(user.name);
    },
    { scope: "worker" },
  ],
  ldapOnlyUser: [
    async ({ runId }, use) => {
      const user = addLdapUser(`${userPrefix}${runId}-ldaponly`);
      await use(user);
      deleteLdapUser(user.name);
    },
    { scope: "worker" },
  ],

  workspaces: async ({}, use) => {
    const created: Workspace[] = [];
    await use({
      async create(owner, name, { template, running = true } = {}) {
        const ws = createWorkspace(owner.name, name, template);
        created.push(ws);
        if (running) {
          await waitRunning(ws);
          await waitRouted(await waitURL(ws, /^https:\/\/main-/));
        }
        return ws;
      },
      track(ws) {
        created.push(ws);
      },
    });
    for (const ws of created) {
      try {
        deleteWorkspace(ws);
      } catch {
        // ignore: the test may have deleted it
      }
    }
  },

  users: async ({ runId }, use, testInfo) => {
    const created: { name: string; ldap?: boolean }[] = [];
    let seq = 0;
    // a testId is "<hash of the file>-<hash of the test>": the hash of the test makes the name unique
    const testHash = testInfo.testId.split("-").pop()!.slice(0, 8);
    const newName = (suffix: string) => `${userPrefix}${runId}-t${testHash}${seq++}-${suffix}`;
    await use({
      newName,
      create(suffix, opts) {
        const user = createUser(newName(suffix), opts);
        created.push({ name: user.name });
        return user;
      },
      createWithDefaultPassword(suffix) {
        const user = createUserWithDefaultPassword(newName(suffix));
        created.push({ name: user.name });
        return user;
      },
      createLdap(suffix) {
        const user = addLdapUser(newName(suffix));
        created.push({ name: user.name, ldap: true });
        createLdapUser(user.name);
        return user;
      },
      track(name, { ldap } = {}) {
        created.push({ name, ldap });
      },
    });
    for (const u of created) {
      try {
        deleteUser(u.name);
      } catch {
        // ignore: the test may have deleted it
      }
      if (u.ldap) {
        try {
          deleteLdapUser(u.name);
        } catch {
          // ignore
        }
      }
    }
  },

  newContext: async ({ browser }, use) => {
    const contexts: BrowserContext[] = [];
    await use(async () => {
      const context = await newContextOf(browser);
      contexts.push(context);
      return context;
    });
    for (const c of contexts) await c.close();
  },
});

/** browser.newContext() does not use the options of the config, so set them here */
const newContextOf = (browser: Browser) =>
  browser.newContext({ baseURL: dashboardURL, ignoreHTTPSErrors: true });

export { expect } from "@playwright/test";
