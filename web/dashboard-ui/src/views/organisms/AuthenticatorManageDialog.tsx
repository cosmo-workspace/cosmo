import {
  Close,
  Delete,
  KeyOutlined,
  VerifiedOutlined,
} from "@mui/icons-material";
import {
  Alert,
  Button,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  Divider,
  Grid,
  IconButton,
  Tooltip,
  Typography,
  useMediaQuery,
  useTheme,
} from "@mui/material";
import Box from "@mui/material/Box";
import { useSnackbar } from "notistack";
import { useEffect, useState } from "react";
import { base64url } from "../../components/Base64";
import { DialogContext } from "../../components/ContextProvider";
import { errorMessage } from "../../components/errorMessage";
import { User } from "../../proto/gen/dashboard/v1alpha1/user_pb";
import { Credential } from "../../proto/gen/dashboard/v1alpha1/webauthn_pb";
import { useWebAuthnService } from "../../services/DashboardServices";
import { EditableTypography } from "../atoms/EditableTypography";
import { EllipsisTypography } from "../atoms/EllipsisTypography";
import { TextFieldLabel } from "../atoms/TextFieldLabel";
import { timestampDate } from "@bufbuild/protobuf/wkt";
/**
 * view
 */

/**
 * The confirmation to remove a credential, in the same style as the deletions of the users and the workspaces.
 */
export const CredentialRemoveDialog: React.FC<{
  credential: Credential;
  onClose: () => void;
  onRemove: () => Promise<void>;
}> = ({ credential, onClose, onRemove }) => {
  const [lock, setLock] = useState(false);
  return (
    <Dialog open={true} onClose={onClose} fullWidth maxWidth={"xs"}>
      <DialogTitle>
        Remove Credential
        <IconButton
          aria-label="Close"
          sx={{
            position: "absolute",
            right: 8,
            top: 8,
            color: (theme) => theme.palette.grey[500],
          }}
          onClick={onClose}
        >
          <Close />
        </IconButton>
      </DialogTitle>
      <DialogContent>
        <TextFieldLabel
          label="Name"
          fullWidth
          value={credential.displayName}
          startAdornmentIcon={<KeyOutlined />}
        />
        <Typography
          variant="caption"
          color="text.secondary"
          sx={{ display: "block", mt: 1, wordBreak: "break-all" }}
        >
          ID: {credential.id}
        </Typography>
      </DialogContent>
      <DialogActions>
        <Alert
          severity="warning"
          action={
            <>
              <Checkbox
                color="warning"
                slotProps={{ input: { "aria-label": "Confirm the removal" } }}
                onChange={(e) => setLock(e.target.checked)}
              />
              <Button
                variant="contained"
                color="secondary"
                disabled={!lock}
                onClick={() => {
                  onRemove().then(() => onClose());
                }}
              >
                Remove
              </Button>
            </>
          }
        >
          This action is NOT recoverable. Are you sure to remove it?
        </Alert>
      </DialogActions>
    </Dialog>
  );
};

export const AuthenticatorManageDialog: React.FC<{
  onClose: () => void;
  user: User;
}> = ({ onClose, user }) => {
  console.log("AuthenticatorManageDialog");
  const webauthnService = useWebAuthnService();
  const { enqueueSnackbar } = useSnackbar();

  const [credentials, setCredentials] = useState<Credential[]>([]);
  // the credential to remove, which the confirmation is shown for
  const [removing, setRemoving] = useState<Credential>();

  const registerdCredId = localStorage.getItem(`credId`);
  const isRegistered = Boolean(
    registerdCredId && credentials.map((c) => c.id).includes(registerdCredId!)
  );

  const [isWebAuthnAvailable, setIsWebAuthnAvailable] = useState(false);

  const checkWebAuthnAvailable = () => {
    if (window.PublicKeyCredential) {
      PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable().then(
        (uvpaa) => {
          setIsWebAuthnAvailable(uvpaa);
        }
      );
    }
  };
  useEffect(() => {
    checkWebAuthnAvailable();
  }, []);

  console.log(
    "credId",
    registerdCredId,
    "isRegistered",
    isRegistered,
    "isWebAuthnAvailable",
    isWebAuthnAvailable
  );

  /**
   * listCredentials
   */
  const listCredentials = async () => {
    console.log("listCredentials");
    try {
      const resp = await webauthnService.listCredentials({
        userName: user.name,
      });
      setCredentials(resp.credentials);
    } catch (error) {
      handleError(error);
    }
  };
  useEffect(() => {
    listCredentials();
  }, []);

  /**
   * registerNewAuthenticator
   */
  const registerNewAuthenticator = async () => {
    try {
      const resp = await webauthnService.beginRegistration({
        userName: user.name,
      });
      const options = JSON.parse(resp.credentialCreationOptions);

      const opt: CredentialCreationOptions = JSON.parse(
        JSON.stringify(options)
      );
      if (options.publicKey?.user.id) {
        opt.publicKey!.user.id = base64url.decode(options.publicKey?.user.id);
      }
      if (options.publicKey?.challenge) {
        opt.publicKey!.challenge = base64url.decode(
          options.publicKey?.challenge
        );
      }

      // Credential is allowed to access only id and type so use any.
      const cred: any = await navigator.credentials.create(opt);
      if (cred === null) {
        console.log("cred is null");
        throw Error("credential is null");
      }

      const credential = {
        id: cred.id,
        rawId: base64url.encode(cred.rawId),
        type: cred.type,
        response: {
          clientDataJSON: base64url.encode(cred.response.clientDataJSON),
          attestationObject: base64url.encode(cred.response.attestationObject),
        },
      };
      localStorage.setItem(`credId`, credential.rawId);

      const finResp = await webauthnService.finishRegistration({
        userName: user.name,
        credentialCreationResponse: JSON.stringify(credential),
      });
      enqueueSnackbar(finResp.message, { variant: "success" });
      listCredentials();
    } catch (error) {
      handleError(error);
    }
  };

  /**
   * removeCredentials
   */
  const removeCredentials = async (id: string) => {
    console.log("removeCredentials");
    try {
      const resp = await webauthnService.deleteCredential({
        userName: user.name,
        credId: id,
      });
      enqueueSnackbar(resp.message, { variant: "success" });
      listCredentials();
      if (id === registerdCredId) {
        localStorage.removeItem(`credId`);
      }
    } catch (error) {
      handleError(error);
    }
  };

  /**
   * updateCredentialName
   */
  const updateCredentialName = async (id: string, name: string) => {
    try {
      const resp = await webauthnService.updateCredential({
        userName: user.name,
        credId: id,
        credDisplayName: name,
      });
      enqueueSnackbar(resp.message, { variant: "success" });
      listCredentials();
    } catch (error) {
      handleError(error);
    }
  };

  /**
   * error handler
   */
  const handleError = (error: any) => {
    console.log(error);
    const msg = errorMessage(error);
    error instanceof DOMException ||
      (msg && enqueueSnackbar(msg, { variant: "error" }));
  };

  const theme = useTheme();
  const sm = useMediaQuery(theme.breakpoints.up("sm"), { noSsr: true });

  return (
    <Dialog open={true} onClose={onClose} fullWidth maxWidth={"sm"}>
      <DialogTitle>WebAuthn Credentials</DialogTitle>
      <DialogContent>
        <Box sx={{ alignItems: "center" }}>
          {credentials.length === 0 ? (
            <Typography>No credentials</Typography>
          ) : (
            <Grid container sx={{ p: 1 }}>
              <Grid size={{ xs: 0, sm: 0.5 }}></Grid>
              <Grid size={{ xs: 3, sm: 1.5 }} sx={{ textAlign: "end" }}>
                {" "}
                <Typography variant="caption" sx={{ display: "block" }}>
                  Created
                </Typography>
              </Grid>
              <Grid size={{ xs: 8, sm: 9 }}>
                <Typography variant="caption" sx={{ display: "block", pl: 2 }}>
                  Credential ID & Name
                </Typography>
              </Grid>
              <Grid size={1}></Grid>
              <Grid size={12}>
                <Divider />
              </Grid>
              {credentials.map((field, index) => {
                return (
                  <>
                    {sm && (
                      <Grid
                        size={{ xs: 0, sm: 0.5 }}
                        sx={{ m: "auto", textAlign: "center", minWidth: 0 }}
                      >
                        {(registerdCredId === field.id && (
                          <Tooltip
                            title="This credential is created in your device"
                            placement="top-end"
                          >
                            <VerifiedOutlined
                              color="success"
                              fontSize="small"
                            />
                          </Tooltip>
                        )) ||
                          undefined}
                      </Grid>
                    )}
                    <Grid
                      size={{ xs: 3, sm: 1.5 }}
                      sx={{ m: "auto", textAlign: "end" }}
                    >
                      <Typography variant="caption" sx={{ display: "block" }}>
                        {field.timestamp &&
                          timestampDate(field.timestamp).toLocaleDateString()}
                      </Typography>
                      <Typography variant="caption" sx={{ display: "block" }}>
                        {field.timestamp &&
                          timestampDate(field.timestamp).toLocaleTimeString()}
                      </Typography>
                    </Grid>
                    <Grid size={{ xs: 8, sm: 9 }} sx={{ m: "auto", p: 2 }}>
                      <EllipsisTypography placement="top">
                        {field.id}
                      </EllipsisTypography>
                      <EditableTypography
                        onSave={(input) => {
                          updateCredentialName(field.id, input);
                        }}
                      >
                        {field.displayName}
                      </EditableTypography>
                    </Grid>
                    <Grid size={1} sx={{ m: "auto", textAlign: "center" }}>
                      <IconButton
                        edge="end"
                        aria-label="delete"
                        onClick={() => setRemoving(field)}
                      >
                        <Delete />
                      </IconButton>
                    </Grid>
                  </>
                );
              })}
            </Grid>
          )}
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={() => onClose()} color="primary">
          Close
        </Button>
        {!isRegistered && isWebAuthnAvailable ? (
          <Button
            onClick={() => registerNewAuthenticator()}
            variant="contained"
            color="secondary"
          >
            Register
          </Button>
        ) : undefined}
      </DialogActions>
      {removing && (
        <CredentialRemoveDialog
          credential={removing}
          onClose={() => setRemoving(undefined)}
          onRemove={() => removeCredentials(removing.id)}
        />
      )}
    </Dialog>
  );
};

/**
 * Context
 */
export const AuthenticatorManageDialogContext = DialogContext<{ user: User }>(
  (props) => <AuthenticatorManageDialog {...props} />
);
