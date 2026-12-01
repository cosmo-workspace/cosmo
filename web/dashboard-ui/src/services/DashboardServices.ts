import { createPromiseClient } from "@connectrpc/connect";
import {
  createConnectTransport,
  createGrpcWebTransport,
} from "@connectrpc/connect-web";
import { useMemo } from "react";
import { AuthService } from "../proto/gen/dashboard/v1alpha1/auth_service_connect";
import { StreamService } from "../proto/gen/dashboard/v1alpha1/event_service_connect";
import { TemplateService } from "../proto/gen/dashboard/v1alpha1/template_service_connect";
import { UserService } from "../proto/gen/dashboard/v1alpha1/user_service_connect";
import { WebAuthnService } from "../proto/gen/dashboard/v1alpha1/webauthn_connect";
import { WorkspaceService } from "../proto/gen/dashboard/v1alpha1/workspace_service_connect";

const transportX = createConnectTransport({
  baseUrl: import.meta.env.BASE_URL,
});

const transport = createGrpcWebTransport({
  baseUrl: import.meta.env.BASE_URL,
});

export function useAuthService() {
  return useMemo(
    () => createPromiseClient(AuthService, transport),
    [AuthService]
  );
}
export function useTemplateService() {
  return useMemo(
    () => createPromiseClient(TemplateService, transport),
    [TemplateService]
  );
}
export function useUserService() {
  return useMemo(
    () => createPromiseClient(UserService, transport),
    [UserService]
  );
}
export function useWorkspaceService() {
  return useMemo(
    () => createPromiseClient(WorkspaceService, transport),
    [WorkspaceService]
  );
}
export function useWebAuthnService() {
  return useMemo(
    () => createPromiseClient(WebAuthnService, transport),
    [WebAuthnService]
  );
}
export function useStreamService() {
  return useMemo(
    () => createPromiseClient(StreamService, transport),
    [StreamService]
  );
}
