import { ConnectError } from "@connectrpc/connect";

/**
 * The message of the error for the users: for an error of the server, without the code such as "[permission_denied]"
 */
export function errorMessage(error: any): string | undefined {
  return error instanceof ConnectError
    ? error.rawMessage || error.message
    : error?.message;
}
