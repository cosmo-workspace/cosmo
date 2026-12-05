import { create } from "@bufbuild/protobuf";
import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { useLogin } from "../../../components/LoginProvider";
import { UserSchema } from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import { RoleChangeDialog } from "../../../views/organisms/RoleChangeDialog";
import { useUserModule } from "../../../views/organisms/UserModule";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../components/LoginProvider");
vi.mock("../../../views/organisms/UserModule");

const renderRoleChangeDialog = () => {
  const userModuleMock = {
    existingRoles: ["cosmo-admin", "team-a"],
    updateRole: vi.fn().mockResolvedValue(undefined),
  };
  (useUserModule as MockedFunction<typeof useUserModule>).mockReturnValue(
    userModuleMock as any
  );
  (useLogin as MockedFunction<typeof useLogin>).mockReturnValue({
    refreshUserInfo: vi.fn().mockResolvedValue(undefined),
  } as any);
  const onClose = vi.fn();
  render(
    <RoleChangeDialog
      onClose={onClose}
      user={create(UserSchema, { name: "tom", roles: ["team-a"] })}
    />
  );
  return { userModuleMock, onClose };
};

/** whether the chip of the role is selected */
const isSelected = (role: string) =>
  screen
    .getByRole("button", { name: role })
    .classList.contains("MuiChip-filled");

//-----------------------------------------------
// test
//-----------------------------------------------
describe("RoleChangeDialog", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("USER-18 add custom roles with Enter in the Change Role dialog", async () => {
    const user = userEvent.setup();
    const { userModuleMock, onClose } = renderRoleChangeDialog();

    await step("1", async () => {
      await user.click(screen.getByRole("button", { name: "Add Custom Role" }));
      await user.type(screen.getByLabelText("Custom Role"), "team-b{Enter}");
      await check.ui(() => {
        expect(isSelected("team-b")).toBe(true);
        expect(screen.getByLabelText("Custom Role")).toHaveValue("");
        expect(userModuleMock.updateRole).not.toHaveBeenCalled();
        expect(onClose).not.toHaveBeenCalled();
      });
    });
    await step("2", async () => {
      expect(isSelected("cosmo-admin")).toBe(false);
      await user.type(
        screen.getByLabelText("Custom Role"),
        "cosmo-admin{Enter}"
      );
      await check.ui(() => {
        expect(isSelected("cosmo-admin")).toBe(true);
        expect(
          screen.getAllByRole("button", { name: "cosmo-admin" })
        ).toHaveLength(1);
        expect(screen.getByLabelText("Custom Role")).toHaveValue("");
        expect(userModuleMock.updateRole).not.toHaveBeenCalled();
      });
    });
    await step("3", async () => {
      await user.click(screen.getByRole("button", { name: "Update" }));
      await check.ui(() => {
        expect(userModuleMock.updateRole).toHaveBeenCalledWith("tom", [
          "cosmo-admin",
          "team-a",
          "team-b",
        ]);
        expect(onClose).toHaveBeenCalled();
      });
    });
  });
});
