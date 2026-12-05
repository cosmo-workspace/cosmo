import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import React from "react";
import { useSnackbar } from "notistack";
import { MemoryRouter, Route, Routes } from "react-router";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { useLogin } from "../../../components/LoginProvider";
import { PasswordChangeDialogContext } from "../../../views/organisms/PasswordChangeDialog";
import { SignIn } from "../../../views/pages/SignIn";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../components/LoginProvider");
vi.mock("notistack", async (importOriginal) => ({
  ...(await importOriginal<typeof import("notistack")>()),
  useSnackbar: vi.fn(),
}));
vi.mock("../../../views/templates/PageTemplate", () => ({
  PageTemplate: ({ children }: { children: React.ReactNode }) => (
    <>{children}</>
  ),
}));

const useLoginMock = useLogin as MockedFunction<typeof useLogin>;
const enqueueSnackbar = vi.fn();

/** the sign in page, at the URL, and the workspaces page */
const renderSignIn = (url = "/signin", loginUser?: { name: string }) => {
  const loginMock = {
    loginUser,
    login: vi.fn().mockResolvedValue({ requirePasswordUpdate: false }),
    loginWithWebAuthn: vi.fn(),
  };
  useLoginMock.mockReturnValue(loginMock as any);
  enqueueSnackbar.mockClear();
  (useSnackbar as MockedFunction<typeof useSnackbar>).mockReturnValue({
    enqueueSnackbar,
  } as any);
  render(
    <MemoryRouter initialEntries={[url]}>
      <PasswordChangeDialogContext.Provider>
        <Routes>
          <Route path="/signin" element={<SignIn />} />
          <Route path="/workspace" element={<p>workspaces page</p>} />
        </Routes>
      </PasswordChangeDialogContext.Provider>
    </MemoryRouter>
  );
  return loginMock;
};

/** the sign in page with redirect_to of another domain than the dashboard (localhost in jsdom) */
const otherDomain = `/signin?redirect_to=${encodeURIComponent("https://evil.test/")}`;

//-----------------------------------------------
// test
//-----------------------------------------------
describe("SignIn page", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  // jsdom has no WebAuthn API (window.PublicKeyCredential), so the page
  // shows the password form.
  it("AUTH-04 sign in with an empty user ID or password", async () => {
    const user = userEvent.setup();
    const loginMock = renderSignIn();
    const userId = screen.getByLabelText("User ID");
    const password = screen.getByLabelText("Password");

    const signIn = () =>
      user.click(screen.getByRole("button", { name: "Sign In" }));

    await step("1", async () => {
      await signIn();
      await check.ui(() => {
        expect(userId).toHaveAccessibleDescription("Required");
        expect(password).toHaveAccessibleDescription("Required");
        expect(loginMock.login).not.toHaveBeenCalled();
      });
    });
    await step("2", async () => {
      await user.type(userId, "tom");
      await signIn();
      await check.ui(() => {
        expect(userId).not.toHaveAccessibleDescription("Required");
        expect(password).toHaveAccessibleDescription("Required");
        expect(loginMock.login).not.toHaveBeenCalled();
      });
    });
    await step("3", async () => {
      await user.clear(userId);
      await user.type(password, "password");
      await signIn();
      await check.ui(() => {
        expect(userId).toHaveAccessibleDescription("Required");
        expect(password).not.toHaveAccessibleDescription("Required");
        expect(loginMock.login).not.toHaveBeenCalled();
      });
    });
    await step("4", async () => {
      await user.type(userId, "tom");
      await signIn();
      await check.ui(() =>
        expect(loginMock.login).toHaveBeenCalledWith("tom", "password")
      );
    });
  });
  it("ignores redirect_to of another domain after the sign in", async () => {
    const user = userEvent.setup();
    const loginMock = renderSignIn(otherDomain);
    await user.type(screen.getByLabelText("User ID"), "tom");
    await user.type(screen.getByLabelText("Password"), "password");
    await user.click(screen.getByRole("button", { name: "Sign In" }));

    expect(loginMock.login).toHaveBeenCalledWith("tom", "password");
    expect(await screen.findByText("workspaces page")).toBeInTheDocument();
    expect(enqueueSnackbar).toHaveBeenCalledWith(
      "The redirect URL is not allowed",
      { variant: "warning" }
    );
  });

  it("ignores redirect_to of another domain when the user has signed in", async () => {
    renderSignIn(otherDomain, { name: "tom" });

    expect(await screen.findByText("workspaces page")).toBeInTheDocument();
    expect(enqueueSnackbar).toHaveBeenCalledWith(
      "The redirect URL is not allowed",
      { variant: "warning" }
    );
  });
});
