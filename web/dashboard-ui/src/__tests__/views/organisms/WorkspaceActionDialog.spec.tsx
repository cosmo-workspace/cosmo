import "@testing-library/jest-dom";
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import {
  Template,
  TemplateSchema,
} from "../../../proto/gen/dashboard/v1alpha1/template_pb";
import {
  User,
  UserSchema,
} from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import { WorkspaceCreateDialog } from "../../../views/organisms/WorkspaceActionDialog";
import {
  useTemplates,
  useWorkspaceModule,
} from "../../../views/organisms/WorkspaceModule";
import { check, step } from "../../testcase";
import { create } from "@bufbuild/protobuf";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../views/organisms/WorkspaceModule");

const renderCreateDialog = () => {
  const workspaceModuleMock = {
    user: create(UserSchema, { name: "tom" }),
    createWorkspace: vi.fn().mockResolvedValue(undefined),
  };
  (
    useWorkspaceModule as MockedFunction<typeof useWorkspaceModule>
  ).mockReturnValue(workspaceModuleMock as any);
  (useTemplates as MockedFunction<typeof useTemplates>).mockReturnValue({
    templates: [create(TemplateSchema, { name: "template1" })],
    getTemplates: vi.fn(),
    hasRequiredAddons: () => true,
  } as any);
  const onClose = vi.fn();
  render(<WorkspaceCreateDialog onClose={onClose} />);
  return { workspaceModuleMock, onClose };
};

//-----------------------------------------------
// test
//-----------------------------------------------
describe("WorkspaceCreateDialog", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("WS-07 create a workspace with an invalid name", async () => {
    const user = userEvent.setup();
    const { workspaceModuleMock, onClose } = renderCreateDialog();
    const name = screen.getByLabelText("Workspace Name");

    /** enter the name, and click Create */
    const create = async (value: string) => {
      await user.clear(name);
      await user.type(name, value);
      await user.click(screen.getByRole("button", { name: "Create" }));
    };

    await step("1", async () => {
      await user.click(screen.getByRole("combobox", { name: "Template" }));
      await user.click(
        within(screen.getByRole("listbox")).getByText("template1")
      );
      await check.ui(() =>
        expect(name).toHaveAccessibleDescription(
          'Lowercase Alphanumeric or "-"'
        )
      );
    });
    // upper case letters, symbols, and "-" at the start or the end
    await step("2", async () => {
      for (const invalid of [
        "Ws1",
        "ws_1",
        "ws.1",
        "ws 1",
        "ws!",
        "-ws",
        "ws-",
      ]) {
        await create(invalid);
        await check.ui(() => {
          expect(name, invalid).toHaveAccessibleDescription(
            'Only lowercase alphanumeric characters or "-" are allowed (start and end with an alphanumeric character)'
          );
          expect(workspaceModuleMock.createWorkspace).not.toHaveBeenCalled();
          expect(onClose).not.toHaveBeenCalled();
        });
      }
    });
    await step("3", async () => {
      await create("ws-1");
      await check.ui(() =>
        expect(workspaceModuleMock.createWorkspace).toHaveBeenCalledWith(
          "tom",
          "ws-1",
          "template1",
          {}
        )
      );
    });
  });
});
