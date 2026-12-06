import { create } from "@bufbuild/protobuf";
import "@testing-library/jest-dom";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { SnackbarProvider } from "notistack";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { UserSchema } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import { CredentialSchema } from "../../../proto/gen/dashboard/v1alpha1/webauthn_pb";
import { useWebAuthnService } from "../../../services/DashboardServices";
import { AuthenticatorManageDialog } from "../../../views/organisms/AuthenticatorManageDialog";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../services/DashboardServices");

/** the dashboard server, where the user "tom" has a credential "my laptop" */
const mockServer = () => {
  const service = {
    listCredentials: vi.fn().mockResolvedValue({
      credentials: [
        create(CredentialSchema, { id: "cred-1", displayName: "my laptop" }),
      ],
    }),
    deleteCredential: vi.fn().mockResolvedValue({ message: "removed" }),
  };
  (
    useWebAuthnService as MockedFunction<typeof useWebAuthnService>
  ).mockReturnValue(service as any);
  return service;
};

//-----------------------------------------------
// test
//-----------------------------------------------
describe("AuthenticatorManageDialog", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("WA-05 cancel the removal of a WebAuthn credential", async () => {
    const user = userEvent.setup();
    const service = mockServer();
    render(
      <SnackbarProvider>
        <AuthenticatorManageDialog
          onClose={vi.fn()}
          user={create(UserSchema, { name: "tom" })}
        />
      </SnackbarProvider>
    );
    const confirmation = () =>
      screen.getByRole("dialog", { name: /Remove Credential/ });

    await step("1", async () => {
      await user.click(await screen.findByRole("button", { name: "delete" }));
      await check.ui(() => {
        expect(within(confirmation()).getByLabelText("Name")).toHaveValue(
          "my laptop"
        );
        expect(
          within(confirmation()).getByRole("button", { name: "Remove" })
        ).toBeDisabled();
      });
    });
    await step("2", async () => {
      await user.click(
        within(confirmation()).getByRole("button", { name: "Close" })
      );
      await check.ui(() => {
        expect(
          screen.queryByRole("dialog", { name: /Remove Credential/ })
        ).not.toBeInTheDocument();
        expect(service.deleteCredential).not.toHaveBeenCalled();
        // the credential is still listed
        expect(
          screen.getByRole("button", { name: "delete" })
        ).toBeInTheDocument();
      });
    });
    await step("3", async () => {
      await user.click(screen.getByRole("button", { name: "delete" }));
      await user.click(
        within(confirmation()).getByRole("checkbox", {
          name: "Confirm the removal",
        })
      );
      await user.click(
        within(confirmation()).getByRole("button", { name: "Remove" })
      );
      await check.ui(() =>
        expect(service.deleteCredential).toHaveBeenCalledWith({
          userName: "tom",
          credId: "cred-1",
        })
      );
    });
  });
});
