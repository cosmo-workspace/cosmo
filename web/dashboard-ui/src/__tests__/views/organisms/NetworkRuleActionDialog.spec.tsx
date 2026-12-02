import "@testing-library/jest-dom";
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MockedFunction, afterEach, describe, expect, it, vi } from "vitest";
import {
  Workspace,
  WorkspaceSchema,
} from "../../../proto/gen/dashboard/v1alpha1/workspace_pb";
import { NetworkRuleUpsertDialog } from "../../../views/organisms/NetworkRuleActionDialog";
import { useNetworkRule } from "../../../views/organisms/WorkspaceModule";
import { check, step } from "../../testcase";
import { create } from "@bufbuild/protobuf";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("../../../views/organisms/WorkspaceModule");

const renderAddDialog = () => {
  const networkRuleMock = { upsertNetwork: vi.fn().mockResolvedValue({}) };
  (useNetworkRule as MockedFunction<typeof useNetworkRule>).mockReturnValue(
    networkRuleMock as any
  );
  const workspace = create(WorkspaceSchema, { name: "ws1", ownerName: "tom" });
  const onClose = vi.fn();
  render(
    <NetworkRuleUpsertDialog
      workspace={workspace}
      index={1}
      onClose={onClose}
    />
  );
  return { networkRuleMock, workspace, onClose };
};

//-----------------------------------------------
// test
//-----------------------------------------------
describe("NetworkRuleUpsertDialog", () => {
  afterEach(() => {
    vi.restoreAllMocks();
    cleanup();
  });

  it("NET-15 add a network rule with an invalid port number", async () => {
    const user = userEvent.setup();
    const { networkRuleMock, workspace, onClose } = renderAddDialog();
    const port = screen.getByLabelText("Port Number");

    /** enter the port number, and click ADD */
    const add = async (value: string) => {
      await user.clear(port);
      if (value) await user.type(port, value);
      await user.click(screen.getByRole("button", { name: "ADD" }));
    };
    const notAdded = () => {
      expect(networkRuleMock.upsertNetwork).not.toHaveBeenCalled();
      expect(onClose).not.toHaveBeenCalled();
    };

    await step("1", async () => {
      for (const value of ["0", "-1"]) {
        await add(value);
        await check.ui(() => {
          expect(port, `port "${value}"`).toHaveAccessibleDescription("Min 1");
          notAdded();
        });
      }
    });
    await step("2", async () => {
      await add("65536");
      await check.ui(() => {
        expect(port).toHaveAccessibleDescription("Max 65535");
        notAdded();
      });
    });
    await step("3", async () => {
      await add("");
      await check.ui(() => {
        expect(port).toHaveAccessibleDescription("Required");
        notAdded();
      });
    });
    await step("4", async () => {
      await add("8081");
      await check.ui(() =>
        expect(networkRuleMock.upsertNetwork).toHaveBeenCalledWith(
          workspace,
          expect.objectContaining({ portNumber: 8081 }),
          1
        )
      );
    });
  });
});
