import { createClient } from "@connectrpc/connect";
import {
  createConnectTransport,
  createGrpcWebTransport,
} from "@connectrpc/connect-web";
import { useMemo } from "react";
import { AuthService } from "../proto/gen/dashboard/v1alpha1/auth_service_pb";
import { StreamService } from "../proto/gen/dashboard/v1alpha1/event_service_pb";
import { TemplateService } from "../proto/gen/dashboard/v1alpha1/template_service_pb";
import { UserService } from "../proto/gen/dashboard/v1alpha1/user_service_pb";
import { WebAuthnService } from "../proto/gen/dashboard/v1alpha1/webauthn_pb";
import { WorkspaceService } from "../proto/gen/dashboard/v1alpha1/workspace_service_pb";

const transportX = createConnectTransport({
  baseUrl: import.meta.env.BASE_URL,
});

const transport = createGrpcWebTransport({
  baseUrl: import.meta.env.BASE_URL,
});

export function useAuthService() {
  return useMemo(() => createClient(AuthService, transport), [AuthService]);
}
export function useTemplateService() {
  return useMemo(
    () => createClient(TemplateService, transport),
    [TemplateService]
  );
}
export function useUserService() {
  return useMemo(() => createClient(UserService, transport), [UserService]);
}
export function useWorkspaceService() {
  return useMemo(
    () => createClient(WorkspaceService, transport),
    [WorkspaceService]
  );
}
export function useWebAuthnService() {
  return useMemo(
    () => createClient(WebAuthnService, transport),
    [WebAuthnService]
  );
}
export function useStreamService() {
  return useMemo(() => createClient(StreamService, transport), [StreamService]);
}
