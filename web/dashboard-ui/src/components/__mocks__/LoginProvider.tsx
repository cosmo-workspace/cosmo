import { Code, ConnectError } from "@connectrpc/connect";
import { useSnackbar } from "notistack";
import { useNavigate } from "react-router";
import { vi } from "vitest";
import { errorMessage } from "../errorMessage";

/**
 * Manual mock used by vi.mock("<path>/components/LoginProvider").
 *
 * useHandleError behaves like the real one with the mocked hooks,
 * so that tests can check the error notifications.
 * Keep it in sync with useHandleError in ../LoginProvider.tsx.
 */
export const useLogin = vi.fn();

export const LoginProvider = vi.fn();

export const useHandleError = vi.fn(() => {
  const { enqueueSnackbar } = useSnackbar();
  const navigate = useNavigate();
  const { clearLoginUser } = useLogin();

  const handleError = (error: any, options?: { quiet?: boolean }) => {
    if (
      error instanceof ConnectError &&
      (error.code === Code.Unauthenticated ||
        (error.message.includes("302") && error.code === Code.Unknown))
    ) {
      clearLoginUser();
      navigate("/signin");
      const msg = error.message.includes("302")
        ? "session expired"
        : errorMessage(error);
      msg && enqueueSnackbar(msg, { variant: "error" });
    } else if (!options?.quiet) {
      const msg = errorMessage(error);
      msg && enqueueSnackbar(msg, { variant: "error" });
    }
    throw error;
  };
  return { handleError };
});
