import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import { PasswordDialogContext } from "../../../views/organisms/PasswordDialog";
import {
  UserCreateConfirmDialogContext,
  UserCreateDialog,
} from "../../../views/organisms/UserActionDialog";
import {
  useTemplates,
  useUserModule,
} from "../../../views/organisms/UserModule";
import { check, step } from "../../testcase";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../views/organisms/UserModule");

const renderCreateDialog = (existingRoles: string[] = []) => {
  const userModuleMock = {
    existingRoles,
    createUser: vi.fn().mockResolvedValue(undefined),
    getUsers: vi.fn(),
  };
  (useUserModule as MockedFunction<typeof useUserModule>).mockReturnValue(
    userModuleMock as any
  );
  (useTemplates as MockedFunction<typeof useTemplates>).mockReturnValue({
    templates: [],
    getUserAddonTemplates: vi.fn(),
  } as any);
  render(
    <PasswordDialogContext.Provider>
      <UserCreateConfirmDialogContext.Provider>
        <UserCreateDialog onClose={vi.fn()} />
      </UserCreateConfirmDialogContext.Provider>
    </PasswordDialogContext.Provider>
  );
  return { userModuleMock };
};

//-----------------------------------------------
// test
//-----------------------------------------------
describe("UserCreateDialog", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("USER-04 create a user with an invalid name", async () => {
    const user = userEvent.setup();
    const { userModuleMock } = renderCreateDialog();
    const id = screen.getByLabelText("User ID");
    const charsError =
      'Only lowercase alphanumeric characters or "-" are allowed (start and end with an alphanumeric character)';

    /** enter the user ID, and click Confirm */
    const confirm = async (value: string) => {
      await user.clear(id);
      if (value) await user.type(id, value);
      await user.click(screen.getByRole("button", { name: "Confirm" }));
    };
    const notCreated = () => {
      expect(screen.queryByText("Create?")).not.toBeInTheDocument();
      expect(userModuleMock.createUser).not.toHaveBeenCalled();
    };

    await step("1", async () => {
      for (const value of ["Tom", "tom_1", "tom.1", "-tom", "tom-"]) {
        await confirm(value);
        await check.ui(() => {
          expect(id, `user ID "${value}"`).toHaveAccessibleDescription(
            charsError
          );
          notCreated();
        });
      }
    });
    await step("2", async () => {
      await confirm("a".repeat(51));
      await check.ui(() => {
        expect(id).toHaveAccessibleDescription("Max 50 characters");
        notCreated();
      });
    });
    await step("3", async () => {
      await confirm("");
      await check.ui(() => {
        expect(id).toHaveAccessibleDescription("Required");
        notCreated();
      });
    });
    await step("4", async () => {
      await confirm("tom-1");
      await check.ui(async () =>
        expect(await screen.findByText("Create?")).toBeInTheDocument()
      );
    });
  });

  it("USER-19 add custom roles with Enter in the dialog to create a user", async () => {
    const user = userEvent.setup();
    const { userModuleMock } = renderCreateDialog(["team-a"]);
    const customRole = () => screen.getByLabelText("Custom Role");
    /** whether the chip of the role is selected */
    const isSelected = (role: string) =>
      screen
        .getByRole("button", { name: role })
        .classList.contains("MuiChip-filled");

    await step("1", async () => {
      // with a valid user ID, a submitted form would open the confirmation
      await user.type(screen.getByLabelText("User ID"), "tom-1");
      await user.click(screen.getByRole("button", { name: "Add Custom Role" }));
      await user.type(customRole(), "team-b{Enter}");
      await check.ui(() => {
        expect(isSelected("team-b")).toBe(true);
        expect(customRole()).toHaveValue("");
        expect(screen.queryByText("Create?")).not.toBeInTheDocument();
      });
    });
    await step("2", async () => {
      await user.type(customRole(), "team-a{Enter}");
      await check.ui(() => {
        expect(isSelected("team-a")).toBe(true);
        expect(screen.getAllByRole("button", { name: "team-a" })).toHaveLength(
          1
        );
        expect(screen.queryByText("Create?")).not.toBeInTheDocument();
      });
    });
    await step("3", async () => {
      await user.click(screen.getByRole("button", { name: "Confirm" }));
      await user.click(await screen.findByRole("button", { name: "Create" }));
      await check.ui(() =>
        expect(userModuleMock.createUser).toHaveBeenCalledWith(
          "tom-1",
          expect.anything(),
          expect.anything(),
          ["team-a", "team-b"],
          expect.anything()
        )
      );
    });
  });
});
