import { Code, ConnectError } from "@connectrpc/connect";
import { create } from "@bufbuild/protobuf";
import { cleanup, renderHook, waitFor } from "@testing-library/react";
import { useSnackbar } from "notistack";
import React from "react";
import { act } from "react-dom/test-utils";
import {
  MockedFunction,
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
  vi,
} from "vitest";
import { LoginProvider, useLogin } from "../../components/LoginProvider";
import { useProgress } from "../../components/ProgressProvider";
import {
  LoginResponse,
  LoginResponseSchema,
  VerifyResponse,
  VerifyResponseSchema,
} from "../../proto/gen/dashboard/v1alpha1/auth_service_pb";
import { User, UserSchema } from "../../proto/gen/dashboard/v1alpha1/user_pb";
import {
  GetUserResponse,
  GetUserResponseSchema,
  UpdateUserPasswordResponse,
  UpdateUserPasswordResponseSchema,
} from "../../proto/gen/dashboard/v1alpha1/user_service_pb";
import {
  useAuthService,
  useStreamService,
  useUserService,
} from "../../services/DashboardServices";
import { timestampFromDate } from "@bufbuild/protobuf/wkt";

//--------------------------------------------------
// mock definition
//--------------------------------------------------

vi.mock("notistack");
vi.mock("../../services/DashboardServices");
vi.mock("../../components/ProgressProvider");
vi.mock("react-router", () => ({
  //useHistory: vi.fn(),
}));

type MockedMemberFunction<T extends (...args: any) => any> = {
  [P in keyof ReturnType<T>]: MockedFunction<ReturnType<T>[P]>;
};

const useSnackbarMock = useSnackbar as MockedFunction<typeof useSnackbar>;
const snackbarMock: MockedMemberFunction<typeof useSnackbar> = {
  enqueueSnackbar: vi.fn(),
  closeSnackbar: vi.fn(),
};

const useProgressMock = useProgress as MockedFunction<typeof useProgress>;
const progressMock: MockedMemberFunction<typeof useProgress> = {
  setMask: vi.fn(),
  releaseMask: vi.fn(),
};

const authService = useAuthService as MockedFunction<typeof useAuthService>;
const authMock: MockedMemberFunction<typeof useAuthService> = {
  verify: vi.fn(),
  login: vi.fn(),
  logout: vi.fn(),
};

const userService = useUserService as MockedFunction<typeof useUserService>;
const userMock: MockedMemberFunction<typeof useUserService> = {
  getUser: vi.fn(),
  getUsers: vi.fn(),
  deleteUser: vi.fn(),
  createUser: vi.fn(),
  updateUserDisplayName: vi.fn(),
  updateUserPassword: vi.fn(),
  updateUserRole: vi.fn(),
};

const streamService = useStreamService as MockedFunction<
  typeof useStreamService
>;
const streamMock = {
  streamingEvents: vi.fn(),
};

// A stream that sends nothing and fails when it is aborted.
async function* waitAbort(signal?: AbortSignal) {
  await new Promise((_, reject) =>
    signal?.addEventListener("abort", () => reject(new Error("aborted")))
  );
}

//-----------------------------------------------
// test
//-----------------------------------------------

describe("LoginProvider", () => {
  beforeEach(async () => {
    useSnackbarMock.mockReturnValue(snackbarMock);
    useProgressMock.mockReturnValue(progressMock);
    authService.mockReturnValue(authMock);
    userService.mockReturnValue(userMock);
    streamService.mockReturnValue(streamMock as any);
  });

  afterEach(() => {
    // expect(snackbarMock.enqueueSnackbar.mock.calls).toMatchSnapshot('enqueueSnackbar calls');
    expect(snackbarMock.enqueueSnackbar.mock.calls).toMatchSnapshot();
    // reset the implementations of the mocks too, e.g. the rejected logout of a test:
    // restoreAllMocks does not reset the mocks made with vi.fn(), and beforeEach sets them again
    vi.resetAllMocks();
    cleanup();
  });

  async function renderUseLogin() {
    const utils = renderHook(() => useLogin(), {
      wrapper: ({ children }) => <LoginProvider>{children}</LoginProvider>,
    });
    await waitFor(async () => {
      expect(utils.result.current).not.toBeNull();
    });
    return utils;
  }

  describe("verify", () => {
    it("✅ ok", async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: create(UserSchema, {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          }),
        })
      );

      const { result } = await renderUseLogin();
      expect(result.current.loginUser).toMatchSnapshot();
    });

    it("❌ ng / id is undefined", async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: undefined as any,
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );

      const { result } = await renderUseLogin();
      expect(result.current.loginUser).toMatchSnapshot();
    });

    it("❌ ng", async () => {
      authMock.verify.mockRejectedValue(new Error("[mock] verify error"));
      const { result } = await renderUseLogin();
      expect(result.current.loginUser).toMatchSnapshot();
    });

    it("❌ getUser error", async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );

      userMock.getUser.mockRejectedValue(new Error("[mock] getUser error"));

      const { result } = await renderUseLogin();
      expect(result.current.loginUser).toMatchSnapshot();
    });
  });

  describe("login", () => {
    it("✅ ok", async () => {
      authMock.login.mockResolvedValue(
        create(LoginResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: true,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: create(UserSchema, {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          }),
        })
      );
      const { result } = await renderUseLogin();
      // await act(async () => {
      await expect(
        result.current.login("user1", "password1")
      ).resolves.toMatchSnapshot();
      // });
      await waitFor(async () => {
        expect(result.current.loginUser).not.toBeUndefined();
      });
      expect(result.current.loginUser).toMatchSnapshot();
    });

    it("❌ ng", async () => {
      authMock.login.mockResolvedValue(
        create(LoginResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: true,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          },
        })
      );
      authMock.login.mockRejectedValue(new Error("[mock] login error"));
      const { result } = await renderUseLogin();
      await act(async () => {
        await expect(
          result.current.login("user1", "password1")
        ).rejects.toMatchSnapshot();
      });
      await waitFor(async () => {
        expect(result.current).not.toBeNull();
      });
      expect(result.current.loginUser).toMatchSnapshot();
    });

    it("❌ error of the server", async () => {
      authMock.login.mockRejectedValue(
        new ConnectError("incorrect user or password", Code.PermissionDenied)
      );
      const { result } = await renderUseLogin();
      await act(async () => {
        await expect(
          result.current.login("user1", "password1")
        ).rejects.toThrow("incorrect user or password");
      });
      // only the message, without the code such as "[permission_denied]"
      expect(snackbarMock.enqueueSnackbar).toHaveBeenCalledWith(
        "incorrect user or password",
        { variant: "error" }
      );
    });

    it("❌ getUser error", async () => {
      const { result } = await renderUseLogin();

      authMock.login.mockResolvedValue(
        create(LoginResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: true,
        })
      );

      userMock.getUser.mockRejectedValue(new Error("[mock] getUser error"));

      await act(async () => {
        await expect(
          result.current.login("user1", "password1")
        ).rejects.toMatchSnapshot();
      });
      expect(result.current.loginUser).toMatchSnapshot();
    });
  });

  describe("refreshUserInfo", () => {
    describe("not login", () => {
      it("✅ ok", async () => {
        const { result } = await renderUseLogin();
        await expect(
          result.current.refreshUserInfo()
        ).resolves.toMatchSnapshot();
        expect(result.current.loginUser).toMatchSnapshot();
      });
    });

    describe("logined", () => {
      beforeEach(async () => {
        authMock.verify.mockResolvedValueOnce(
          create(VerifyResponseSchema, {
            userName: "user1",
            expireAt: timestampFromDate(new Date("2022/11/4")),
            requirePasswordUpdate: false,
          })
        );
        userMock.getUser.mockResolvedValue(
          create(GetUserResponseSchema, {
            user: {
              name: "user1",
              roles: ["CosmoAdmin"],
              displayName: "user1 name",
            },
          })
        );
      });

      it("✅ ok", async () => {
        const { result } = await renderUseLogin();
        await act(async () => {
          await expect(
            result.current.refreshUserInfo()
          ).resolves.toMatchSnapshot();
        });
        expect(result.current.loginUser).toMatchSnapshot();
      });
    });
  });

  describe("logout", () => {
    beforeEach(async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          },
        })
      );
    });

    it("✅ ok", async () => {
      const { result } = await renderUseLogin();
      await act(async () => {
        await expect(result.current.logout()).resolves.toMatchSnapshot();
      });
      await waitFor(async () => {
        expect(result.current.loginUser).toBeUndefined();
      });
      expect(authMock.logout.mock.calls).toMatchSnapshot("logout calls");
    });

    it("❌ error", async () => {
      const { result } = await renderUseLogin();
      authMock.logout.mockRejectedValue(new Error("[mock] logout error"));
      await act(async () => {
        await expect(result.current.logout()).rejects.toMatchSnapshot();
      });
      await waitFor(async () => {
        expect(result.current.loginUser).toBeUndefined();
      });
      expect(authMock.logout.mock.calls).toMatchSnapshot("logout calls");
    });
  });

  describe("updatePassword", () => {
    beforeEach(async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          },
        })
      );
    });

    it("✅ ok", async () => {
      const { result } = await renderUseLogin();
      userMock.updateUserPassword.mockResolvedValue(
        create(UpdateUserPasswordResponseSchema, {
          message: "ok",
        })
      );
      await expect(
        result.current.updataPassword("oldpw", "newpw")
      ).resolves.toMatchSnapshot();
      expect(userMock.updateUserPassword.mock.calls).toMatchSnapshot(
        "putUserPassword calls"
      );
    });

    it("❌ error", async () => {
      const { result } = await renderUseLogin();
      userMock.updateUserPassword.mockRejectedValue(
        new Error("[mock] updateUserPassword error")
      );
      await expect(
        result.current.updataPassword("oldpw", "newpw")
      ).rejects.toMatchSnapshot();
      expect(userMock.updateUserPassword.mock.calls).toMatchSnapshot(
        "putUserPassword calls"
      );
    });
  });

  describe("watchMyEvents", () => {
    beforeEach(async () => {
      authMock.verify.mockResolvedValueOnce(
        create(VerifyResponseSchema, {
          userName: "user1",
          expireAt: timestampFromDate(new Date("2022/11/4")),
          requirePasswordUpdate: false,
        })
      );
      userMock.getUser.mockResolvedValue(
        create(GetUserResponseSchema, {
          user: {
            name: "user1",
            roles: ["CosmoAdmin"],
            displayName: "user1 name",
          },
        })
      );
      streamMock.streamingEvents.mockImplementation((_, options) =>
        waitAbort(options?.signal)
      );
    });

    it("✅ opens one stream when called twice", async () => {
      const { result } = await renderUseLogin();
      act(() => {
        result.current.watchMyEvents();
        result.current.watchMyEvents();
      });
      expect(streamMock.streamingEvents).toHaveBeenCalledTimes(1);
      expect(streamMock.streamingEvents.mock.calls[0][0]).toEqual({
        userName: "user1",
      });
    });

    it("✅ opens the stream again after it ends", async () => {
      const { result } = await renderUseLogin();
      streamMock.streamingEvents.mockImplementationOnce(async function* () {});
      act(() => {
        result.current.watchMyEvents();
      });
      // wait for the end of the stream
      await act(async () => {});
      act(() => {
        result.current.watchMyEvents();
      });
      expect(streamMock.streamingEvents).toHaveBeenCalledTimes(2);
    });

    it("✅ closes the stream when signing out", async () => {
      const { result } = await renderUseLogin();
      act(() => {
        result.current.watchMyEvents();
      });
      const signal: AbortSignal =
        streamMock.streamingEvents.mock.calls[0][1].signal;
      expect(signal.aborted).toBe(false);
      authMock.logout.mockResolvedValueOnce({} as any);
      await act(async () => {
        await result.current.logout();
      });
      await waitFor(async () => {
        expect(signal.aborted).toBe(true);
      });
    });
  });
});
