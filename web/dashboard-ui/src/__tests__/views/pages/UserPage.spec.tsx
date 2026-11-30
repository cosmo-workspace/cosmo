import "@testing-library/jest-dom";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SnackbarProvider } from "notistack";
import React from "react";
import { ErrorBoundary } from "react-error-boundary";
import { MemoryRouter } from "react-router-dom";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { LoginProvider } from "../../../components/LoginProvider";
import { ProgressProvider } from "../../../components/ProgressProvider";
import { User } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import {
  useAuthService,
  useStreamService,
  useUserService,
} from "../../../services/DashboardServices";
import { UserContext } from "../../../views/organisms/UserModule";
import { UserNameChangeDialogContext } from "../../../views/organisms/UserNameChangeDialog";
import { UserPage } from "../../../views/pages/UserPage";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../services/DashboardServices");
vi.mock("../../../views/templates/PageTemplate", () => ({
  PageTemplate: ({ children }: { children: React.ReactNode }) => (
    <>{children}</>
  ),
}));
// DataGrid does not render the rows in jsdom, which has no layout.
// It is replaced with a list of the rows given to it.
vi.mock("@mui/x-data-grid", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@mui/x-data-grid")>()),
  DataGrid: ({ rows }: { rows: { id: string }[] }) => (
    <ul aria-label="users">
      {rows.map((row) => (
        <li key={row.id}>{row.id}</li>
      ))}
    </ul>
  ),
}));

/** the dashboard server, where the admin has signed in */
const mockServer = (users: User[]) => {
  const admin = new User({ name: "admin", roles: ["cosmo-admin"] });
  (useAuthService as MockedFunction<typeof useAuthService>).mockReturnValue({
    verify: vi.fn().mockResolvedValue({ userName: "admin" }),
  } as any);
  (useUserService as MockedFunction<typeof useUserService>).mockReturnValue({
    getUser: vi.fn().mockResolvedValue({ user: admin }),
    getUsers: vi.fn().mockResolvedValue({ items: [admin, ...users] }),
  } as any);
  (useStreamService as MockedFunction<typeof useStreamService>).mockReturnValue(
    { streamingEvents: vi.fn(() => new Promise(() => {})) } as any
  );
};

const renderPage = () =>
  render(
    <SnackbarProvider>
      <ProgressProvider>
        <MemoryRouter initialEntries={["/user"]}>
          <LoginProvider>
            <UserContext.Provider>
              {/* provided by App */}
              <UserNameChangeDialogContext.Provider>
                {/* PageTemplate, replaced by the mock, has the same ErrorBoundary */}
                <ErrorBoundary fallback={<p>Something went wrong...</p>}>
                  <UserPage />
                </ErrorBoundary>
              </UserNameChangeDialogContext.Provider>
            </UserContext.Provider>
          </LoginProvider>
        </MemoryRouter>
      </ProgressProvider>
    </SnackbarProvider>
  );

const shownUsers = () =>
  within(screen.getByRole("list", { name: "users" }))
    .queryAllByRole("listitem")
    .map((v) => v.textContent);

//-----------------------------------------------
// test
//-----------------------------------------------
describe("UserPage", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("USER-11 filter users by role", async () => {
    const user = userEvent.setup();
    mockServer([
      new User({ name: "alice", roles: ["team-a"] }),
      new User({ name: "bob", roles: ["team-b"] }),
      new User({ name: "carol", roles: ["team-a", "team-b"] }),
      new User({ name: "dave" }),
    ]);

    await step("1", async () => {
      renderPage();
      expect(await screen.findByText("dave")).toBeInTheDocument();
      await check.ui(() =>
        expect(shownUsers()).toEqual(["admin", "alice", "bob", "carol", "dave"])
      );
    });
    await step("2", async () => {
      // open the filter
      await user.click(
        within(screen.getByText("Filter by Roles").parentElement!).getAllByRole(
          "button"
        )[0]
      );
      await user.click(screen.getByRole("button", { name: "team-a" }));
      await check.ui(() => expect(shownUsers()).toEqual(["alice", "carol"]));
    });
    await step("3", async () => {
      // more than one role: the users with any of the roles
      await user.click(screen.getByRole("button", { name: "team-b" }));
      await check.ui(() =>
        expect(shownUsers()).toEqual(["alice", "bob", "carol"])
      );
    });
    await step("4", async () => {
      // unselect a role
      await user.click(screen.getByRole("button", { name: "team-a" }));
      await check.ui(() => expect(shownUsers()).toEqual(["bob", "carol"]));
    });
  });

  // Known issue: the search text is used as a regular expression
  // (new RegExp(search)), and "(" throws SyntaxError.
  it.fails(
    "USER-16 search users with a character of regular expressions",
    async () => {
      const user = userEvent.setup();
      mockServer([new User({ name: "alice" })]);

      await step("1", async () => {
        renderPage();
        await check.ui(async () =>
          expect(await screen.findByText("alice")).toBeInTheDocument()
        );
      });
      await step("2", async () => {
        await user.type(screen.getByPlaceholderText("Search"), "{(}");
        await check.ui(() => {
          expect(
            screen.queryByText("Something went wrong...")
          ).not.toBeInTheDocument();
          expect(screen.getByPlaceholderText("Search")).toHaveValue("(");
          expect(shownUsers()).toEqual([]);
        });
      });
    }
  );
});
