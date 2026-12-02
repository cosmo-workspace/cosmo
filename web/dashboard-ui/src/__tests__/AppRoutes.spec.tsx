import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import App from "../App";
import { User, UserSchema } from "../proto/gen/dashboard/v1alpha1/user_pb";
import {
  useAuthService,
  useStreamService,
  useUserService,
} from "../services/DashboardServices";
import { check, step } from "./testcase";
import { create } from "@bufbuild/protobuf";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../services/DashboardServices");
// the pages are replaced, to check only the routing
vi.mock("../views/pages/SignIn", () => ({
  SignIn: () => <h1>sign in page</h1>,
}));
vi.mock("../views/pages/WorkspacePage", () => ({
  WorkspacePage: () => <h1>workspace page</h1>,
}));
vi.mock("../views/pages/UserPage", () => ({
  UserPage: () => <h1>user page</h1>,
}));
vi.mock("../views/pages/EventPage", () => ({
  EventPage: () => <h1>event page</h1>,
}));
vi.mock("../views/pages/TemplatePage", () => ({
  TemplatePage: () => <h1>template page</h1>,
}));

/** the dashboard server, where the user "tom" has signed in */
const mockSignedInServer = () => {
  (useAuthService as MockedFunction<typeof useAuthService>).mockReturnValue({
    verify: vi.fn().mockResolvedValue({ userName: "tom" }),
  } as any);
  (useUserService as MockedFunction<typeof useUserService>).mockReturnValue({
    getUser: vi
      .fn()
      .mockResolvedValue({ user: create(UserSchema, { name: "tom" }) }),
  } as any);
  (useStreamService as MockedFunction<typeof useStreamService>).mockReturnValue(
    { streamingEvents: vi.fn(() => new Promise(() => {})) } as any
  );
};

//-----------------------------------------------
// test
//-----------------------------------------------
describe("App routes", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
    window.location.hash = "";
  });

  it("AUTH-08 open a page that does not exist after signing in", async () => {
    mockSignedInServer();

    await step("1", async () => {
      window.location.hash = "#/unknown";
      render(<App />);
      await check.ui(async () =>
        expect(
          await screen.findByRole("heading", { name: "workspace page" })
        ).toBeInTheDocument()
      );
      await check.ui(() => expect(window.location.hash).toBe("#/workspace"));
    });
  });
});
