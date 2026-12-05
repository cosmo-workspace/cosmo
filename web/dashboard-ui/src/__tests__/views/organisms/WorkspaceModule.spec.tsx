import { Code, ConnectError } from "@connectrpc/connect";
import { create, protoInt64 } from "@bufbuild/protobuf";
import { act, cleanup, renderHook } from "@testing-library/react";
import { useSnackbar } from "notistack";
import React from "react";
import { MemoryRouter } from "react-router";
import {
  MockedFunction,
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";
import { useLogin } from "../../../components/LoginProvider";
import { useProgress } from "../../../components/ProgressProvider";
import {
  Event,
  EventSchema,
} from "../../../proto/gen/dashboard/v1alpha1/event_pb";
import {
  Template,
  TemplateSchema,
} from "../../../proto/gen/dashboard/v1alpha1/template_pb";
import {
  GetWorkspaceTemplatesResponse,
  GetWorkspaceTemplatesResponseSchema,
} from "../../../proto/gen/dashboard/v1alpha1/template_service_pb";
import {
  DeletePolicy,
  User,
  UserSchema,
} from "../../../proto/gen/dashboard/v1alpha1/user_pb";
import {
  GetEventsResponse,
  GetEventsResponseSchema,
  GetUsersResponse,
  GetUsersResponseSchema,
} from "../../../proto/gen/dashboard/v1alpha1/user_service_pb";
import {
  NetworkRule,
  NetworkRuleSchema,
  Workspace,
  WorkspaceSchema,
} from "../../../proto/gen/dashboard/v1alpha1/workspace_pb";
import {
  CreateWorkspaceResponse,
  CreateWorkspaceResponseSchema,
  DeleteNetworkRuleResponse,
  DeleteNetworkRuleResponseSchema,
  DeleteWorkspaceResponse,
  DeleteWorkspaceResponseSchema,
  GetWorkspaceResponse,
  GetWorkspaceResponseSchema,
  GetWorkspacesResponse,
  GetWorkspacesResponseSchema,
  UpdateWorkspaceResponse,
  UpdateWorkspaceResponseSchema,
  UpsertNetworkRuleResponse,
  UpsertNetworkRuleResponseSchema,
} from "../../../proto/gen/dashboard/v1alpha1/workspace_service_pb";
import {
  useTemplateService,
  useUserService,
  useWorkspaceService,
} from "../../../services/DashboardServices";
import {
  WORKSPACES_REFRESH_INTERVAL,
  WorkspaceContext,
  computeStatus,
  useNetworkRule,
  useTemplates,
  useWorkspaceModule,
  wskey,
} from "../../../views/organisms/WorkspaceModule";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";

//--------------------------------------------------
// mock definition
//--------------------------------------------------
vi.mock("notistack");
vi.mock("../../../components/LoginProvider");
vi.mock("../../../services/DashboardServices");
vi.mock("../../../components/ProgressProvider");
vi.mock("react-router", async (importOriginal) => ({
  ...(await importOriginal<typeof import("react-router")>()),
  useNavigate: () => vi.fn(),
}));

type MockedMemberFunction<T extends (...args: any) => any> = {
  [P in keyof ReturnType<T>]: MockedFunction<ReturnType<T>[P]>;
};

const useWorkspaceServiceMock = useWorkspaceService as MockedFunction<
  typeof useWorkspaceService
>;
const wsMock: MockedMemberFunction<typeof useWorkspaceService> = {
  getWorkspace: vi.fn(),
  getWorkspaces: vi.fn(),
  deleteWorkspace: vi.fn(),
  deleteNetworkRule: vi.fn(),
  createWorkspace: vi.fn(),
  updateWorkspace: vi.fn(),
  upsertNetworkRule: vi.fn(),
};
const useUserServiceMock = useUserService as MockedFunction<
  typeof useUserService
>;
const userMock: MockedMemberFunction<typeof useUserService> = {
  getUser: vi.fn(),
  getUsers: vi.fn(),
  getEvents: vi.fn(),
  deleteUser: vi.fn(),
  createUser: vi.fn(),
  updateUserDisplayName: vi.fn(),
  updateUserPassword: vi.fn(),
  updateUserRole: vi.fn(),
  updateUserAddons: vi.fn(),
  updateUserDeletePolicy: vi.fn(),
};
const useTemplateServiceMock = useTemplateService as MockedFunction<
  typeof useTemplateService
>;
const templateMock: MockedMemberFunction<typeof useTemplateService> = {
  getWorkspaceTemplates: vi.fn(),
  getUserAddonTemplates: vi.fn(),
};
const useLoginMock = useLogin as MockedFunction<typeof useLogin>;
const loginMock = (loginUser?: User) =>
  ({
    loginUser: loginUser,
    verifyLogin: vi.fn(),
    login: vi.fn(),
    loginWithWebAuthn: vi.fn(),
    logout: vi.fn(),
    refreshUserInfo: vi.fn(),
    updataPassword: vi.fn(),
    clearLoginUser: vi.fn(),
    myEvents: [],
    getMyEvents: vi.fn(),
    watchMyEvents: vi.fn(),
    newEventsCount: 0,
    setNewEventsCount: vi.fn(),
    clock: new Date(),
    updateClock: vi.fn(),
  }) as ReturnType<typeof useLogin>;
const useProgressMock = useProgress as MockedFunction<typeof useProgress>;
const progressMock: MockedMemberFunction<typeof useProgress> = {
  setMask: vi.fn(),
  releaseMask: vi.fn(),
};
const useSnackbarMock = useSnackbar as MockedFunction<typeof useSnackbar>;
const snackbarMock: MockedMemberFunction<typeof useSnackbar> = {
  enqueueSnackbar: vi.fn(),
  closeSnackbar: vi.fn(),
};

//--------------------------------------------------
// mock data definition
//--------------------------------------------------
function newWorkspace(
  name: string,
  user: User,
  tmpl: Template,
  replicas = 1,
  phase = "Running",
  network: NetworkRule[] = []
): Workspace {
  return create(WorkspaceSchema, {
    name: name,
    ownerName: user.name,
    spec: {
      template: tmpl.name,
      replicas: protoInt64.parse(replicas),
      vars: { xxx: "XXXX", yyy: "YYYY" },
      network: network,
    },
    status: { phase: phase, mainUrl: "" },
  });
}
function newEvent(id: string, wsName: string, minutes: number): Event {
  return create(EventSchema, {
    id: id,
    type: "Normal",
    reason: "Synced",
    regardingWorkspace: wsName,
    eventTime: timestampFromDate(new Date(2024, 0, 1, 0, minutes)),
  });
}

const user1: User = create(UserSchema, {
  name: "user1",
  roles: ["cosmo-admin"],
  displayName: "user1 name",
});
const user2: User = create(UserSchema, {
  name: "user2",
  displayName: "user2 name",
});
const tmpl1: Template = create(TemplateSchema, { name: "tmpl1" });
const tmpl2: Template = create(TemplateSchema, {
  name: "tmpl2",
  requiredVars: [{ varName: "var1" }, { varName: "var2" }],
});
const tmpl3: Template = create(TemplateSchema, { name: "tmpl3" });
const ws11 = newWorkspace("ws11", user1, tmpl1);
const ws12 = newWorkspace("ws12", user1, tmpl2);
const ws13 = newWorkspace("ws13", user1, tmpl1);
const ws14 = newWorkspace("ws14", user1, tmpl1);

function setupMocks(loginUser?: User) {
  useSnackbarMock.mockReturnValue(snackbarMock);
  useProgressMock.mockReturnValue(progressMock);
  useWorkspaceServiceMock.mockReturnValue(wsMock);
  useUserServiceMock.mockReturnValue(userMock);
  useTemplateServiceMock.mockReturnValue(templateMock);
  useLoginMock.mockReturnValue(loginMock(loginUser));
  wsMock.getWorkspaces.mockResolvedValue(
    create(GetWorkspacesResponseSchema, { items: [ws11, ws13, ws12] })
  );
  userMock.getEvents.mockResolvedValue(
    create(GetEventsResponseSchema, { items: [] })
  );
  userMock.getUsers.mockResolvedValue(
    create(GetUsersResponseSchema, { items: [user1, user2] })
  );
}

function teardownMocks() {
  vi.clearAllTimers();
  vi.useRealTimers();
  vi.restoreAllMocks();
  cleanup();
}

/** render the hook and wait for the initial effects to finish */
async function renderWithWorkspaceContext<T>(hook: () => T, url = "/") {
  const rendered = renderHook(hook, {
    wrapper: ({ children }) => (
      <MemoryRouter initialEntries={[url]}>
        <WorkspaceContext.Provider>{children}</WorkspaceContext.Provider>
      </MemoryRouter>
    ),
  });
  await act(async () => {});
  return rendered;
}

/** advance fake timers and wait for the polling requests */
async function advance(ms: number) {
  await act(async () => {
    await vi.advanceTimersByTimeAsync(ms);
  });
}

//-----------------------------------------------
// test
//-----------------------------------------------
describe("computeStatus", () => {
  it("Stopping", () => {
    expect(computeStatus(newWorkspace("", user1, tmpl1, 0, "Running"))).toEqual(
      "Stopping"
    );
  });
  it("Stopped", () => {
    expect(computeStatus(newWorkspace("", user1, tmpl1, 0, "Stopped"))).toEqual(
      "Stopped"
    );
  });
  it("Starting", () => {
    expect(computeStatus(newWorkspace("", user1, tmpl1, 1, "Stopped"))).toEqual(
      "Starting"
    );
  });
  it("Running", () => {
    expect(computeStatus(newWorkspace("", user1, tmpl1, 1, "Running"))).toEqual(
      "Running"
    );
  });
  it("Other", () => {
    expect(
      computeStatus(newWorkspace("", user1, tmpl1, -1, "Pending"))
    ).toEqual("Pending");
  });
});

describe("useWorkspace", () => {
  beforeEach(() => setupMocks());
  afterEach(teardownMocks);

  const render = (url?: string) =>
    renderWithWorkspaceContext(() => useWorkspaceModule(), url);

  describe("getWorkspaces", () => {
    it("normal", async () => {
      const { result } = await render();
      await act(async () => {
        await result.current.getWorkspaces(user1.name);
      });
      expect(Object.keys(result.current.workspaces).sort()).toEqual([
        "ws11-user1",
        "ws12-user1",
        "ws13-user1",
      ]);
      expect(wsMock.getWorkspaces).toHaveBeenLastCalledWith({
        userName: user1.name,
        includeShared: true,
      });
    });

    it("normal empty", async () => {
      const { result } = await render();
      wsMock.getWorkspaces.mockResolvedValue(
        create(GetWorkspacesResponseSchema, { items: [] })
      );
      await act(async () => {
        await result.current.getWorkspaces(user1.name);
      });
      expect(result.current.workspaces).toEqual({});
    });

    it("attach events to each workspace in time order", async () => {
      const { result } = await render();
      userMock.getEvents.mockResolvedValue(
        create(GetEventsResponseSchema, {
          items: [
            newEvent("e2", "ws11", 2),
            newEvent("e3", "ws13", 3),
            newEvent("e1", "ws11", 1),
          ],
        })
      );
      await act(async () => {
        await result.current.getWorkspaces(user1.name);
      });
      const wss = result.current.workspaces;
      expect(wss[wskey(ws11)].events.map((e) => e.id)).toEqual(["e1", "e2"]);
      expect(wss[wskey(ws13)].events.map((e) => e.id)).toEqual(["e3"]);
      expect(wss[wskey(ws12)].events).toEqual([]);
    });

    it("apply only the result of the latest call", async () => {
      const { result } = await render();
      let resolveOld: (v: GetWorkspacesResponse) => void = () => {};
      wsMock.getWorkspaces
        .mockReturnValueOnce(new Promise((resolve) => (resolveOld = resolve)))
        .mockResolvedValueOnce(
          create(GetWorkspacesResponseSchema, { items: [ws13] })
        );
      await act(async () => {
        const old = result.current.getWorkspaces(user1.name);
        await result.current.getWorkspaces(user1.name);
        resolveOld(create(GetWorkspacesResponseSchema, { items: [ws11] }));
        await old;
      });
      expect(Object.keys(result.current.workspaces)).toEqual(["ws13-user1"]);
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.getWorkspaces.mockRejectedValue(
        new ConnectError("[mock] getWorkspaces error", Code.Unauthenticated)
      );
      await expect(result.current.getWorkspaces(user1.name)).rejects.toThrow(
        "[mock] getWorkspaces error"
      );
      // without the code of the error
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "[mock] getWorkspaces error",
        { variant: "error" }
      );
    });
  });

  describe("users for admin", () => {
    it("get users on load", async () => {
      setupMocks(user1);
      const { result } = await render(`/?user=${user1.name}`);
      expect(userMock.getUsers).toHaveBeenCalled();
      expect(result.current.users.map((u) => u.name)).toEqual([
        user1.name,
        user2.name,
      ]);
      expect(result.current.user.name).toEqual(user1.name);
      expect(snackbarMock.enqueueSnackbar).not.toHaveBeenCalled();
    });

    it("notify if the user in url is not found", async () => {
      setupMocks(user1);
      await render("/?user=notfound");
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "User notfound is not found",
        { variant: "error" }
      );
    });

    it("do not get users if not admin", async () => {
      setupMocks(user2);
      await render(`/?user=${user2.name}`);
      expect(userMock.getUsers).not.toHaveBeenCalled();
    });
  });

  describe("refresh in the background", () => {
    beforeEach(() => {
      vi.useFakeTimers();
    });

    const setVisibility = (state: DocumentVisibilityState) =>
      vi.spyOn(document, "visibilityState", "get").mockReturnValue(state);

    it("refresh the list periodically without the mask", async () => {
      const { result } = await render(`/?user=${user1.name}`);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(1);
      expect(progressMock.setMask).toHaveBeenCalledTimes(1);

      wsMock.getWorkspaces.mockResolvedValue(
        create(GetWorkspacesResponseSchema, { items: [ws11, ws14] })
      );
      await advance(WORKSPACES_REFRESH_INTERVAL - 1);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(1);
      await advance(1);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(2);
      expect(wsMock.getWorkspaces).toHaveBeenLastCalledWith({
        userName: user1.name,
        includeShared: true,
      });
      expect(Object.keys(result.current.workspaces).sort()).toEqual([
        "ws11-user1",
        "ws14-user1",
      ]);
      expect(progressMock.setMask).toHaveBeenCalledTimes(1);
      expect(progressMock.releaseMask).toHaveBeenCalledTimes(1);
    });

    it("do not refresh while the tab is hidden, and refresh when it becomes visible", async () => {
      await render(`/?user=${user1.name}`);
      const visibility = setVisibility("hidden");
      await act(async () => {
        document.dispatchEvent(new window.Event("visibilitychange"));
      });
      await advance(WORKSPACES_REFRESH_INTERVAL * 3);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(1);

      visibility.mockReturnValue("visible");
      await act(async () => {
        document.dispatchEvent(new window.Event("visibilitychange"));
      });
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(2);
    });

    it("stop refreshing when the page is closed", async () => {
      const { unmount } = await render(`/?user=${user1.name}`);
      unmount();
      await advance(WORKSPACES_REFRESH_INTERVAL * 3);
      await act(async () => {
        document.dispatchEvent(new window.Event("visibilitychange"));
      });
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(1);
    });

    it("keep a workspace being polled that is not in the list yet", async () => {
      const { result } = await render(`/?user=${user1.name}`);
      wsMock.getWorkspace.mockResolvedValue(
        create(GetWorkspaceResponseSchema, {
          workspace: newWorkspace("ws14", user1, tmpl1, 1, "Creating"),
        })
      );
      await act(async () => {
        await result.current.pollingWorkspace(ws14);
      });
      expect(result.current.checkIsPolling()).toBe(true);

      await advance(WORKSPACES_REFRESH_INTERVAL);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(2);
      expect(Object.keys(result.current.workspaces).sort()).toEqual([
        "ws11-user1",
        "ws12-user1",
        "ws13-user1",
        "ws14-user1",
      ]);
      expect(result.current.checkIsPolling()).toBe(true);
      act(() => result.current.stopAllPolling());
      expect(result.current.checkIsPolling()).toBe(false);
    });

    it("show no errors, except an expired session", async () => {
      await render(`/?user=${user1.name}`);
      wsMock.getWorkspaces.mockRejectedValue(
        new ConnectError("[mock] getWorkspaces error", Code.Unavailable)
      );
      await advance(WORKSPACES_REFRESH_INTERVAL);
      expect(wsMock.getWorkspaces).toHaveBeenCalledTimes(2);
      expect(snackbarMock.enqueueSnackbar).not.toHaveBeenCalled();

      wsMock.getWorkspaces.mockRejectedValue(
        new ConnectError("[mock] session error", Code.Unauthenticated)
      );
      await advance(WORKSPACES_REFRESH_INTERVAL);
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "[mock] session error",
        { variant: "error" }
      );
      expect(useLoginMock.mock.results[0].value.clearLoginUser).toHaveBeenCalled();
    });
  });

  describe("pollingWorkspace", () => {
    beforeEach(() => {
      vi.useFakeTimers();
    });

    const state = (result: any, ws: Workspace) =>
      result.current.workspaces[wskey(ws)];

    it("poll every 6 seconds until running", async () => {
      const { result } = await render();
      wsMock.getWorkspace
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Creating"),
          })
        )
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Pending"),
          })
        )
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Running"),
          })
        );

      await act(async () => {
        await result.current.pollingWorkspace(ws12);
      });
      expect(wsMock.getWorkspace).toHaveBeenCalledTimes(1);
      expect(state(result, ws12).status.phase).toEqual("Creating");
      expect(result.current.checkIsPolling()).toBe(true);

      await advance(1000);
      expect(wsMock.getWorkspace).toHaveBeenCalledTimes(2);
      expect(state(result, ws12).status.phase).toEqual("Pending");
      expect(state(result, ws12).isPolling()).toBe(true);

      await advance(5000);
      expect(wsMock.getWorkspace).toHaveBeenCalledTimes(2);
      await advance(1000);
      expect(wsMock.getWorkspace).toHaveBeenCalledTimes(3);
      expect(state(result, ws12).status.phase).toEqual("Running");
      expect(state(result, ws12).isPolling()).toBe(false);
      expect(state(result, ws12).progress).toEqual(120);
      expect(result.current.checkIsPolling()).toBe(false);
    });

    it("poll until stopped", async () => {
      const { result } = await render();
      const stopping = newWorkspace("ws12", user1, tmpl2, 0, "Running");
      wsMock.getWorkspace
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, { workspace: stopping })
        )
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 0, "Stopped"),
          })
        );

      await act(async () => {
        await result.current.pollingWorkspace(stopping);
      });
      expect(computeStatus(state(result, ws12))).toEqual("Stopping");

      await advance(1000);
      expect(state(result, ws12).status.phase).toEqual("Stopped");
      expect(state(result, ws12).isPolling()).toBe(false);
    });

    it("keep polling until all network urls are ready", async () => {
      const { result } = await render();
      const rule = (url: string) =>
        create(NetworkRuleSchema, {
          customHostPrefix: "main",
          portNumber: 8080,
          url,
        });
      wsMock.getWorkspace
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Running", [
              rule(""),
            ]),
          })
        )
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Running", [
              rule(""),
            ]),
          })
        )
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, {
            workspace: newWorkspace("ws12", user1, tmpl2, 1, "Running", [
              rule("https://main-ws12.example.com"),
            ]),
          })
        );

      await act(async () => {
        await result.current.pollingWorkspace(ws12);
      });
      await advance(1000);
      expect(state(result, ws12).isPolling()).toBe(true);

      await advance(6000);
      expect(state(result, ws12).spec.network[0].url).toEqual(
        "https://main-ws12.example.com"
      );
      expect(state(result, ws12).isPolling()).toBe(false);
    });

    it("stop polling after the limit", async () => {
      const { result } = await render();
      const stopping = newWorkspace("ws12", user1, tmpl2, 0, "Running");
      wsMock.getWorkspace.mockResolvedValue(
        create(GetWorkspaceResponseSchema, { workspace: stopping })
      );

      await act(async () => {
        await result.current.pollingWorkspace(stopping);
      });
      await advance(120 * 1000);
      expect(state(result, ws12).isPolling()).toBe(true);
      await advance(1000);
      expect(state(result, ws12).isPolling()).toBe(false);
    });

    it("stop polling on error", async () => {
      const { result } = await render();
      const stopping = newWorkspace("ws12", user1, tmpl2, 0, "Running");
      wsMock.getWorkspace
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, { workspace: stopping })
        )
        .mockRejectedValueOnce(new Error("[mock] getWorkspace error"));

      await act(async () => {
        await result.current.pollingWorkspace(stopping);
      });
      await advance(1000);
      expect(state(result, ws12).isPolling()).toBe(false);
    });

    it("keep polling on error while creating", async () => {
      const { result } = await render();
      const creating = newWorkspace("ws12", user1, tmpl2, 1, "Creating");
      wsMock.getWorkspace
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, { workspace: creating })
        )
        .mockRejectedValueOnce(new Error("[mock] getWorkspace error"))
        .mockResolvedValueOnce(
          create(GetWorkspaceResponseSchema, { workspace: ws12 })
        );

      await act(async () => {
        await result.current.pollingWorkspace(creating);
      });
      await advance(1000);
      expect(state(result, ws12).isPolling()).toBe(true);

      await advance(6000);
      expect(state(result, ws12).status.phase).toEqual("Running");
      expect(state(result, ws12).isPolling()).toBe(false);
    });

    it("stopAllPolling", async () => {
      const { result } = await render();
      wsMock.getWorkspace.mockResolvedValue(
        create(GetWorkspaceResponseSchema, {
          workspace: newWorkspace("ws12", user1, tmpl2, 1, "Creating"),
        })
      );
      await act(async () => {
        await result.current.pollingWorkspace(ws12);
      });
      expect(result.current.checkIsPolling()).toBe(true);

      act(() => result.current.stopAllPolling());
      expect(result.current.checkIsPolling()).toBe(false);
    });
  });

  describe("createWorkspace", () => {
    it("normal", async () => {
      vi.useFakeTimers();
      const { result } = await render();
      wsMock.createWorkspace.mockResolvedValueOnce(
        create(CreateWorkspaceResponseSchema, {
          message: "ok",
          workspace: ws14,
        })
      );
      wsMock.getWorkspace.mockResolvedValue(
        create(GetWorkspaceResponseSchema, {
          workspace: newWorkspace("ws14", user1, tmpl1, 1, "Creating"),
        })
      );
      await act(async () => {
        await result.current.createWorkspace(
          ws14.ownerName,
          ws14.name,
          ws14.spec!.template,
          { var1: "VAL1" }
        );
      });
      expect(wsMock.createWorkspace).toHaveBeenCalledWith({
        userName: ws14.ownerName,
        wsName: ws14.name,
        template: ws14.spec!.template,
        vars: { var1: "VAL1" },
      });
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith("ok", {
        variant: "success",
      });
      const created = result.current.workspaces[wskey(ws14)];
      expect(created.status!.phase).toEqual("Creating");
      expect(created.isPolling()).toBe(true);
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.createWorkspace.mockRejectedValue(
        new Error("[mock] createWorkspace error")
      );
      await expect(
        result.current.createWorkspace(
          ws14.ownerName,
          ws14.name,
          ws14.spec!.template,
          {}
        )
      ).rejects.toThrow("[mock] createWorkspace error");
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "[mock] createWorkspace error",
        { variant: "error" }
      );
      expect(result.current.workspaces[wskey(ws14)]).toBeUndefined();
    });
  });

  describe.each([
    {
      name: "runWorkspace",
      replicas: 1,
      message: "Successfully run workspace",
    },
    {
      name: "stopWorkspace",
      replicas: 0,
      message: "Successfully stopped workspace",
    },
  ] as const)("$name", ({ name, replicas, message }) => {
    it("normal", async () => {
      vi.useFakeTimers();
      const { result } = await render();
      const updated = newWorkspace("ws11", user1, tmpl1, replicas, "Running");
      wsMock.updateWorkspace.mockResolvedValueOnce(
        create(UpdateWorkspaceResponseSchema, {
          message: "ok",
          workspace: updated,
        })
      );
      wsMock.getWorkspace.mockResolvedValue(
        create(GetWorkspaceResponseSchema, { workspace: updated })
      );
      await act(async () => {
        await result.current[name](ws11);
      });
      expect(wsMock.updateWorkspace).toHaveBeenCalledWith({
        userName: ws11.ownerName,
        wsName: ws11.name,
        replicas: protoInt64.parse(replicas),
      });
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(message, {
        variant: "success",
      });
      expect(wsMock.getWorkspace).toHaveBeenCalled();
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.updateWorkspace.mockRejectedValue(
        new Error("[mock] updateWorkspace error")
      );
      await expect(result.current[name](ws11)).rejects.toThrow(
        "[mock] updateWorkspace error"
      );
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "[mock] updateWorkspace error",
        { variant: "error" }
      );
    });
  });

  describe("updateDeletePolicy", () => {
    it("normal", async () => {
      const { result } = await render();
      await act(async () => {
        await result.current.getWorkspaces(user1.name);
      });
      const kept = create(WorkspaceSchema, {
        ...ws11,
        deletePolicy: DeletePolicy.keep,
      });
      wsMock.updateWorkspace.mockResolvedValueOnce(
        create(UpdateWorkspaceResponseSchema, {
          message: "ok",
          workspace: kept,
        })
      );
      let ret: Workspace | undefined;
      await act(async () => {
        ret = await result.current.updateDeletePolicy(ws11, DeletePolicy.keep);
      });
      expect(wsMock.updateWorkspace).toHaveBeenCalledWith({
        userName: ws11.ownerName,
        wsName: ws11.name,
        deletePolicy: DeletePolicy.keep,
      });
      expect(ret?.deletePolicy).toEqual(DeletePolicy.keep);
      expect(result.current.workspaces[wskey(ws11)].deletePolicy).toEqual(
        DeletePolicy.keep
      );
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith("ok", {
        variant: "success",
      });
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.updateWorkspace.mockRejectedValue(
        new Error("[mock] updateWorkspace error")
      );
      await expect(
        result.current.updateDeletePolicy(ws11, DeletePolicy.keep)
      ).rejects.toThrow("[mock] updateWorkspace error");
    });
  });

  describe("deleteWorkspace", () => {
    it("normal", async () => {
      const { result } = await render();
      await act(async () => {
        await result.current.getWorkspaces(user1.name);
      });
      wsMock.deleteWorkspace.mockResolvedValueOnce(
        create(DeleteWorkspaceResponseSchema, {
          message: "ok",
          workspace: ws11,
        })
      );
      wsMock.getWorkspaces.mockResolvedValue(
        create(GetWorkspacesResponseSchema, { items: [ws12, ws13] })
      );
      await act(async () => {
        await result.current.deleteWorkspace(ws11);
      });
      expect(wsMock.deleteWorkspace).toHaveBeenCalledWith({
        userName: ws11.ownerName,
        wsName: ws11.name,
      });
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith("ok", {
        variant: "success",
      });
      expect(result.current.workspaces[wskey(ws11)]).toBeUndefined();
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.deleteWorkspace.mockRejectedValue(
        new Error("[mock] deleteWorkspace error")
      );
      await expect(result.current.deleteWorkspace(ws11)).rejects.toThrow(
        "[mock] deleteWorkspace error"
      );
    });
  });
});

describe("useTemplates", () => {
  beforeEach(() => setupMocks());
  afterEach(teardownMocks);

  it("normal sorted by name", async () => {
    const { result } = renderHook(() => useTemplates());
    templateMock.getWorkspaceTemplates.mockResolvedValue(
      create(GetWorkspaceTemplatesResponseSchema, {
        items: [tmpl1, tmpl3, tmpl2],
      })
    );
    await act(async () => {
      await result.current.getTemplates();
    });
    expect(result.current.templates.map((t) => t.name)).toEqual([
      "tmpl1",
      "tmpl2",
      "tmpl3",
    ]);
  });

  it("normal empty", async () => {
    const { result } = renderHook(() => useTemplates());
    templateMock.getWorkspaceTemplates.mockResolvedValue(
      create(GetWorkspaceTemplatesResponseSchema, { items: [] })
    );
    await act(async () => {
      await result.current.getTemplates();
    });
    expect(result.current.templates).toEqual([]);
  });

  it("error", async () => {
    const { result } = renderHook(() => useTemplates());
    templateMock.getWorkspaceTemplates.mockRejectedValue(
      new Error("[mock] getWorkspaceTemplates error")
    );
    await expect(result.current.getTemplates()).rejects.toThrow(
      "[mock] getWorkspaceTemplates error"
    );
    expect(result.current.templates).toEqual([]);
  });

  describe("hasRequiredAddons", () => {
    const tmplWithAddon = create(TemplateSchema, {
      name: "tmpl-addon",
      requiredUseraddons: ["addon1", "addon2"],
    });
    const hasRequiredAddons = (t: Template, user: User) =>
      renderHook(() => useTemplates()).result.current.hasRequiredAddons(
        t,
        user
      );

    it("no required addons", () => {
      expect(hasRequiredAddons(tmpl1, user1)).toBe(true);
    });
    it("user has only one of required addons", () => {
      const user = create(UserSchema, {
        name: "u",
        addons: [{ template: "addon2" }],
      });
      expect(hasRequiredAddons(tmplWithAddon, user)).toBe(false);
    });
    it("user has all of required addons", () => {
      const user = create(UserSchema, {
        name: "u",
        addons: [
          { template: "addon2" },
          { template: "other" },
          { template: "addon1" },
        ],
      });
      expect(hasRequiredAddons(tmplWithAddon, user)).toBe(true);
    });
    it("user does not have required addons", () => {
      const user = create(UserSchema, {
        name: "u",
        addons: [{ template: "other" }],
      });
      expect(hasRequiredAddons(tmplWithAddon, user)).toBe(false);
    });
  });
});

describe("useNetworkRule", () => {
  const rule = create(NetworkRuleSchema, {
    customHostPrefix: "nw1",
    httpPath: "/path1",
    portNumber: 1111,
    public: false,
  });

  beforeEach(() => {
    setupMocks();
    vi.useFakeTimers();
    wsMock.getWorkspace.mockResolvedValue(
      create(GetWorkspaceResponseSchema, { workspace: ws11 })
    );
  });
  afterEach(teardownMocks);

  const render = () => renderWithWorkspaceContext(() => useNetworkRule());

  describe("upsertNetwork", () => {
    it("normal", async () => {
      const { result } = await render();
      wsMock.upsertNetworkRule.mockResolvedValue(
        create(UpsertNetworkRuleResponseSchema, {
          message: "ok",
          networkRule: rule,
        })
      );
      await act(async () => {
        await result.current.upsertNetwork(ws11, rule, 1);
      });
      expect(wsMock.upsertNetworkRule).toHaveBeenCalledWith({
        userName: ws11.ownerName,
        wsName: ws11.name,
        networkRule: rule,
        index: 1,
      });
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith("ok", {
        variant: "success",
      });
      // refresh the workspace to get the new url
      expect(wsMock.getWorkspace).toHaveBeenCalled();
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.upsertNetworkRule.mockRejectedValue(
        new Error("[mock] upsertNetworkRule error")
      );
      await expect(result.current.upsertNetwork(ws11, rule, 1)).rejects.toThrow(
        "[mock] upsertNetworkRule error"
      );
      expect(wsMock.getWorkspace).not.toHaveBeenCalled();
    });
  });

  describe("removeNetwork", () => {
    it("normal", async () => {
      const { result } = await render();
      wsMock.deleteNetworkRule.mockResolvedValue(
        create(DeleteNetworkRuleResponseSchema, {
          message: "ok",
          networkRule: rule,
        })
      );
      await act(async () => {
        await result.current.removeNetwork(ws11, 1);
      });
      expect(wsMock.deleteNetworkRule).toHaveBeenCalledWith({
        userName: ws11.ownerName,
        wsName: ws11.name,
        index: 1,
      });
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith("ok", {
        variant: "success",
      });
      expect(wsMock.getWorkspace).toHaveBeenCalled();
    });

    it("error", async () => {
      const { result } = await render();
      wsMock.deleteNetworkRule.mockRejectedValue(
        new Error("[mock] deleteNetworkRule error")
      );
      await expect(result.current.removeNetwork(ws11, 1)).rejects.toThrow(
        "[mock] deleteNetworkRule error"
      );
    });
  });
});
