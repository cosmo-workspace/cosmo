import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SnackbarProvider } from "notistack";
import React from "react";
import { ErrorBoundary } from "react-error-boundary";
import { MemoryRouter } from "react-router-dom";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { LoginProvider } from "../../../components/LoginProvider";
import { ProgressProvider } from "../../../components/ProgressProvider";
import { User } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import { Workspace } from "../../../proto/gen/dashboard/v1alpha1/workspace_pb";
import {
  useAuthService,
  useStreamService,
  useUserService,
  useWorkspaceService,
} from "../../../services/DashboardServices";
import { WorkspacePage } from "../../../views/pages/WorkspacePage";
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

const workspace = (name: string) =>
  new Workspace({
    name,
    ownerName: "tom",
    spec: { template: "template1", network: [] },
    status: { phase: "Stopped" },
  });

/** the dashboard server, where the user "tom" has signed in and has the workspaces */
const mockServer = (workspaces: Workspace[]) => {
  const tom = new User({ name: "tom" });
  (useAuthService as MockedFunction<typeof useAuthService>).mockReturnValue({
    verify: vi.fn().mockResolvedValue({ userName: "tom" }),
  } as any);
  (useUserService as MockedFunction<typeof useUserService>).mockReturnValue({
    getUser: vi.fn().mockResolvedValue({ user: tom }),
    getEvents: vi.fn().mockResolvedValue({ items: [] }),
  } as any);
  (useStreamService as MockedFunction<typeof useStreamService>).mockReturnValue(
    { streamingEvents: vi.fn(() => new Promise(() => {})) } as any
  );
  (
    useWorkspaceService as MockedFunction<typeof useWorkspaceService>
  ).mockReturnValue({
    getWorkspaces: vi.fn().mockResolvedValue({ items: workspaces }),
  } as any);
};

const renderPage = () =>
  render(
    <SnackbarProvider>
      <ProgressProvider>
        <MemoryRouter initialEntries={["/workspace"]}>
          <LoginProvider>
            {/* PageTemplate, replaced by the mock, has the same ErrorBoundary */}
            <ErrorBoundary fallback={<p>Something went wrong...</p>}>
              <WorkspacePage />
            </ErrorBoundary>
          </LoginProvider>
        </MemoryRouter>
      </ProgressProvider>
    </SnackbarProvider>
  );

/** names of the workspaces shown on the page */
const shownWorkspaces = (names: string[]) =>
  names.filter((name) => screen.queryAllByText(name, { exact: true }).length);

//-----------------------------------------------
// test
//-----------------------------------------------
describe("WorkspacePage", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("WS-12 search workspaces by name", async () => {
    const user = userEvent.setup();
    const names = ["alpha", "alpha2", "beta"];
    mockServer(names.map(workspace));
    renderPage();
    const search = () => screen.getByPlaceholderText("Search");
    /** clear the search box, and enter the text */
    const searchFor = async (text: string) => {
      await user.clear(search());
      if (text) await user.type(search(), text);
    };

    await step("1", async () => {
      expect(await screen.findByText("beta")).toBeInTheDocument();
      await check.ui(() => expect(shownWorkspaces(names)).toEqual(names));
    });
    await step("2", async () => {
      await searchFor("alpha");
      await check.ui(() =>
        expect(shownWorkspaces(names)).toEqual(["alpha", "alpha2"])
      );
    });
    await step("3", async () => {
      // case insensitive
      await searchFor("BETA");
      await check.ui(() => expect(shownWorkspaces(names)).toEqual(["beta"]));
    });
    await step("4", async () => {
      await searchFor("gamma");
      await check.ui(() => {
        expect(shownWorkspaces(names)).toEqual([]);
        expect(screen.getByText("No Workspaces found.")).toBeInTheDocument();
      });
    });
    await step("5", async () => {
      await searchFor("");
      await check.ui(() => expect(shownWorkspaces(names)).toEqual(names));
    });
  });

  // Known issue: the search text is used as a regular expression
  // (new RegExp(search)), and "(" throws SyntaxError.
  it.fails(
    "WS-19 search workspaces with a character of regular expressions",
    async () => {
      const user = userEvent.setup();
      const names = ["alpha", "beta"];
      mockServer(names.map(workspace));
      renderPage();

      await step("1", async () => {
        expect(await screen.findByText("beta")).toBeInTheDocument();
        await check.ui(() => expect(shownWorkspaces(names)).toEqual(names));
      });
      await step("2", async () => {
        await user.type(screen.getByPlaceholderText("Search"), "{(}");
        await check.ui(() => {
          expect(
            screen.queryByText("Something went wrong...")
          ).not.toBeInTheDocument();
          expect(screen.getByPlaceholderText("Search")).toHaveValue("(");
          expect(screen.getByText("No Workspaces found.")).toBeInTheDocument();
        });
      });
    }
  );
});
