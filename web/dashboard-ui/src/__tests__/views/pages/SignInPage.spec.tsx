import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import React from "react";
import { MemoryRouter } from "react-router-dom";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { useLogin } from "../../../components/LoginProvider";
import { PasswordChangeDialogContext } from "../../../views/organisms/PasswordChangeDialog";
import { SignIn } from "../../../views/pages/SignIn";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../components/LoginProvider");
vi.mock("../../../views/templates/PageTemplate", () => ({
  PageTemplate: ({ children }: { children: React.ReactNode }) => (
    <>{children}</>
  ),
}));

const useLoginMock = useLogin as MockedFunction<typeof useLogin>;

const renderSignIn = () => {
  const loginMock = {
    loginUser: undefined,
    login: vi.fn().mockResolvedValue({ requirePasswordUpdate: false }),
    loginWithWebAuthn: vi.fn(),
  };
  useLoginMock.mockReturnValue(loginMock as any);
  render(
    <MemoryRouter initialEntries={["/signin"]}>
      <PasswordChangeDialogContext.Provider>
        <SignIn />
      </PasswordChangeDialogContext.Provider>
    </MemoryRouter>
  );
  return loginMock;
};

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
});
