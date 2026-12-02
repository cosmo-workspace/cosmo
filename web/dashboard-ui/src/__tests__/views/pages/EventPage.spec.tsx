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
import { Event } from "../../../proto/gen/dashboard/v1alpha1/event_pb";
import { User } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import {
  useAuthService,
  useStreamService,
  useUserService,
} from "../../../services/DashboardServices";
import { EventPage } from "../../../views/pages/EventPage";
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
    <ul aria-label="events">
      {rows.map((row) => (
        <li key={row.id}>{row.id}</li>
      ))}
    </ul>
  ),
}));

/** the dashboard server, where the user "tom" has signed in and has the events */
const mockServer = (events: Event[]) => {
  const tom = new User({ name: "tom" });
  (useAuthService as MockedFunction<typeof useAuthService>).mockReturnValue({
    verify: vi.fn().mockResolvedValue({ userName: "tom" }),
  } as any);
  (useUserService as MockedFunction<typeof useUserService>).mockReturnValue({
    getUser: vi.fn().mockResolvedValue({ user: tom }),
    getEvents: vi.fn().mockResolvedValue({ items: events }),
  } as any);
  (useStreamService as MockedFunction<typeof useStreamService>).mockReturnValue(
    { streamingEvents: vi.fn(() => new Promise(() => {})) } as any
  );
};

const renderPage = () =>
  render(
    <SnackbarProvider>
      <ProgressProvider>
        <MemoryRouter initialEntries={["/event"]}>
          <LoginProvider>
            {/* PageTemplate, replaced by the mock, has the same ErrorBoundary */}
            <ErrorBoundary fallback={<p>Something went wrong...</p>}>
              <EventPage />
            </ErrorBoundary>
          </LoginProvider>
        </MemoryRouter>
      </ProgressProvider>
    </SnackbarProvider>
  );

const shownEvents = () =>
  within(screen.getByRole("list", { name: "events" }))
    .queryAllByRole("listitem")
    .map((v) => v.textContent);

//-----------------------------------------------
// test
//-----------------------------------------------
describe("EventPage", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  // Known issue: the search text is used as a regular expression
  // (new RegExp(search)), and "(" throws SyntaxError.
  it.fails(
    "EVT-05 search events with a character of regular expressions",
    async () => {
      const user = userEvent.setup();
      mockServer([
        new Event({ id: "event1", note: "Back-off pulling image (retry)" }),
        new Event({ id: "event2", note: "Started container" }),
      ]);
      renderPage();
      expect(await screen.findByText("event2")).toBeInTheDocument();

      await step("1", async () => {
        await user.type(screen.getByPlaceholderText("Search"), "{(}");
        await check.ui(() => {
          expect(
            screen.queryByText("Something went wrong...")
          ).not.toBeInTheDocument();
          expect(screen.getByPlaceholderText("Search")).toHaveValue("(");
        });
        // the text is searched as it is
        await check.ui(() => expect(shownEvents()).toEqual(["event1"]));
      });
    }
  );
});
