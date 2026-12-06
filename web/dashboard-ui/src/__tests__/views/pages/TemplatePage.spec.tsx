import { create } from "@bufbuild/protobuf";
import { useMediaQuery } from "@mui/material";
import "@testing-library/jest-dom";
import { cleanup, render, screen, within } from "@testing-library/react";
import { SnackbarProvider } from "notistack";
import React from "react";
import { MemoryRouter } from "react-router";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { LoginProvider } from "../../../components/LoginProvider";
import { ProgressProvider } from "../../../components/ProgressProvider";
import { TemplateSchema } from "../../../proto/gen/dashboard/v1alpha1/template_pb";
import { UserSchema } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import {
  useAuthService,
  useStreamService,
  useTemplateService,
  useUserService,
} from "../../../services/DashboardServices";
import { TemplatePage } from "../../../views/pages/TemplatePage";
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
// the width of the screen
vi.mock("@mui/material", async (importOriginal) => ({
  ...(await importOriginal<typeof import("@mui/material")>()),
  useMediaQuery: vi.fn(),
}));
// render all the rows and columns, whatever the size of jsdom
vi.mock("@mui/x-data-grid", async (importOriginal) => {
  const original = await importOriginal<typeof import("@mui/x-data-grid")>();
  return {
    ...original,
    DataGrid: (props: React.ComponentProps<typeof original.DataGrid>) => (
      <original.DataGrid {...props} disableVirtualization />
    ),
  };
});

/** the dashboard server, where user A has signed in */
const mockServer = () => {
  const userA = create(UserSchema, { name: "usera" });
  (useAuthService as MockedFunction<typeof useAuthService>).mockReturnValue({
    verify: vi.fn().mockResolvedValue({ userName: "usera" }),
  } as any);
  (useUserService as MockedFunction<typeof useUserService>).mockReturnValue({
    getUser: vi.fn().mockResolvedValue({ user: userA }),
  } as any);
  (useStreamService as MockedFunction<typeof useStreamService>).mockReturnValue(
    { streamingEvents: vi.fn(() => new Promise(() => {})) } as any
  );
  (
    useTemplateService as MockedFunction<typeof useTemplateService>
  ).mockReturnValue({
    getWorkspaceTemplates: vi.fn().mockResolvedValue({
      items: [
        create(TemplateSchema, {
          name: "tmpl1",
          description: "the template with a description",
        }),
        create(TemplateSchema, { name: "tmpl2" }),
      ],
    }),
  } as any);
};

const renderPage = () =>
  render(
    <SnackbarProvider>
      <ProgressProvider>
        <MemoryRouter initialEntries={["/template"]}>
          <LoginProvider>
            <TemplatePage />
          </LoginProvider>
        </MemoryRouter>
      </ProgressProvider>
    </SnackbarProvider>
  );

/**
 * find the name of the template, after the page has loaded the templates.
 * The first render of the page with DataGrid can take more than the 1 second of findBy on a busy machine.
 */
const findTemplate = (name: string) =>
  screen.findByText(name, {}, { timeout: 5000 });

/** the headers of the columns, and the texts of the cells of each row */
const shownGrid = () => ({
  headers: screen
    .getAllByRole("columnheader")
    .map((v) => v.textContent)
    .filter((v) => v),
  rows: Object.fromEntries(
    screen
      .getAllByRole("row")
      .filter((row) => row.dataset.id)
      .map((row) => [
        row.dataset.id,
        within(row)
          .getAllByRole("gridcell")
          .map((v) => v.textContent),
      ])
  ),
});

//-----------------------------------------------
// test
//-----------------------------------------------
describe("TemplatePage", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  // the two renders of the page can wait up to 5 seconds each
  it("TPL-06 descriptions of the templates", { timeout: 15000 }, async () => {
    mockServer();
    const useMediaQueryMock = useMediaQuery as MockedFunction<
      typeof useMediaQuery
    >;

    await step("1", async () => {
      useMediaQueryMock.mockReturnValue(true);
      renderPage();
      expect(await findTemplate("tmpl2")).toBeInTheDocument();
      await check.ui(() =>
        expect(shownGrid()).toEqual({
          headers: [
            "Name",
            "Description",
            "Available UserRoles",
            "Dependencies",
          ],
          rows: {
            tmpl1: [
              "",
              "tmpl1",
              "the template with a description",
              "all",
              "-",
              "",
            ],
            tmpl2: ["", "tmpl2", "", "all", "-", ""],
          },
        })
      );
      cleanup();
    });
    await step("2", async () => {
      useMediaQueryMock.mockReturnValue(false);
      renderPage();
      expect(await findTemplate("tmpl2")).toBeInTheDocument();
      await check.ui(() =>
        expect(shownGrid()).toEqual({
          headers: ["Name", "Available UserRoles", "Dependencies"],
          rows: {
            tmpl1: ["", "tmpl1the template with a description", "all", "-", ""],
            tmpl2: ["", "tmpl2", "all", "-", ""],
          },
        })
      );
    });
  });
});
