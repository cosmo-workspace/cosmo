import { PersonOutlineTwoTone } from "@mui/icons-material";
import {
  Button,
  Checkbox,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  FormHelperText,
  Stack,
  TextField,
  Tooltip,
  Typography,
} from "@mui/material";
import React, { useEffect } from "react";
import { UseFormRegisterReturn, useFieldArray, useForm } from "react-hook-form";
import { DialogContext } from "../../components/ContextProvider";
import { useLogin } from "../../components/LoginProvider";
import { Template } from "../../proto/gen/dashboard/v1alpha1/template_pb";
import {
  User,
  UserAddon,
  UserAddonSchema,
} from "../../proto/gen/dashboard/v1alpha1/user_pb";
import { TextFieldLabel } from "../atoms/TextFieldLabel";
import { useTemplates, useUserModule } from "./UserModule";
import { create } from "@bufbuild/protobuf";

const registerMui = ({ ref, ...rest }: UseFormRegisterReturn) => ({
  inputRef: ref,
  ...rest,
});

// Checkbox has no inputRef since MUI 9; pass the ref to its input slot.
const registerMuiCheckbox = ({ ref, ...rest }: UseFormRegisterReturn) => ({
  slotProps: { input: { ref } },
  ...rest,
});

/**
 * view
 */
interface Inputs {
  addons: {
    template: Template;
    enable: boolean;
    vars: string[];
  }[];
}
export const UserAddonChangeDialog: React.FC<{
  onClose: () => void;
  user: User;
}> = ({ onClose, user }) => {
  console.log("UserAddonChangeDialog");
  const hooks = useUserModule();
  const { refreshUserInfo } = useLogin();

  const {
    register,
    handleSubmit,
    watch,
    control,
    formState: { errors },
    setError,
  } = useForm<Inputs>({
    defaultValues: {},
  });

  const { fields: addonsFields, replace: replaceAddons } = useFieldArray({
    control,
    name: "addons",
  });

  const currentAddons = new Map<string, UserAddon>();
  user.addons.forEach((v) => {
    currentAddons.set(v.template, v);
  });

  const templ = useTemplates();
  useEffect(() => {
    templ.getUserAddonTemplates();
  }, []); // eslint-disable-line
  useEffect(() => {
    const tt = templ.templates.map((t) => ({
      template: t,
      enable: false,
      vars: [],
    }));
    replaceAddons(tt);
  }, [templ.templates]); // eslint-disable-line

  return (
    <Dialog open={true} fullWidth maxWidth={"xs"}>
      <DialogTitle>Change UserAddons</DialogTitle>
      <form
        onSubmit={handleSubmit(async (inp: Inputs) => {
          console.log(inp);

          const enabled = inp.addons.filter(
            (v) => v.enable || v.template.isDefaultUserAddon
          );

          // check required addons are enabled
          for (const hasDeps of enabled.filter(
            (v) => v.template.requiredUseraddons.length > 0
          )) {
            for (const req of hasDeps.template.requiredUseraddons) {
              if (enabled.findIndex((v) => v.template.name === req) < 0) {
                setError(
                  `addons.${inp.addons.findIndex(
                    (v) => v.template.name === hasDeps.template.name
                  )}.enable`,
                  {
                    message: `Required: ${hasDeps.template.requiredUseraddons.join(
                      ", "
                    )}`,
                  }
                );
                return;
              }
            }
          }

          const userAddons = enabled.map((inpAddon) => {
            const vars: { [key: string]: string } = {};
            inpAddon.vars.forEach((v, i) => {
              vars[inpAddon.template.requiredVars?.[i].varName!] = v;
            });
            return {
              template: inpAddon.template.name,
              vars: vars,
              clusterScoped: inpAddon.template.isClusterScope,
            };
          });
          const protoUserAddons = userAddons.map((ua) =>
            create(UserAddonSchema, ua)
          );
          console.log("protoUserAddons", protoUserAddons);

          // call API
          await hooks.updateAddons(user.name, protoUserAddons);
          await refreshUserInfo();
          onClose();
        })}
        autoComplete="new-password"
      >
        <DialogContent>
          <Stack spacing={3}>
            <TextFieldLabel
              label="Name"
              fullWidth
              value={user.name}
              startAdornmentIcon={<PersonOutlineTwoTone />}
            />
            <Stack spacing={1}>
              {Boolean(templ.templates.length) && (
                <Typography
                  color="text.secondary"
                  variant="caption"
                  sx={{ display: "block" }}
                >
                  Enable User Addons
                </Typography>
              )}
              {addonsFields.map((field, index) => (
                <React.Fragment key={field.id}>
                  <FormControlLabel
                    label={field.template.name}
                    control={
                      <Tooltip
                        title={field.template.description || "No description"}
                        placement="bottom"
                        arrow
                        enterDelay={1000}
                        describeChild
                      >
                        <Checkbox
                          defaultChecked={
                            Boolean(currentAddons.get(field.template.name)) ||
                            field.template.isDefaultUserAddon ||
                            false
                          }
                          disabled={field.template.isDefaultUserAddon || false}
                          {...registerMuiCheckbox(
                            register(`addons.${index}.enable` as const, {})
                          )}
                        />
                      </Tooltip>
                    }
                  />
                  <FormHelperText
                    error={Boolean(errors.addons?.[index]?.enable)}
                  >
                    {errors.addons?.[index]?.enable?.message}
                  </FormHelperText>
                  {(watch("addons")[index].template.isDefaultUserAddon ||
                    watch("addons")[index].enable) &&
                    field.template.requiredVars.length > 0 && (
                      <Stack spacing={2}>
                        {field.template.requiredVars?.map((required, j) => (
                          <TextField
                            key={field.id + j}
                            size="small"
                            fullWidth
                            label={required.varName}
                            defaultValue={
                              (currentAddons.get(field.template.name) &&
                                currentAddons.get(field.template.name)!.vars[
                                  required.varName
                                ]) ||
                              required.defaultValue
                            }
                            {...registerMui(
                              register(`addons.${index}.vars.${j}` as const, {
                                required: watch("addons")[index].enable,
                              })
                            )}
                            error={Boolean(errors.addons?.[index]?.vars?.[j])}
                            helperText={
                              errors.addons?.[index]?.vars?.[j] && "Required"
                            }
                          />
                        ))}
                      </Stack>
                    )}
                </React.Fragment>
              ))}
            </Stack>
          </Stack>
        </DialogContent>
        <DialogActions>
          <Button onClick={() => onClose()} color="primary">
            Cancel
          </Button>
          <Button type="submit" variant="contained" color="secondary">
            Update
          </Button>
        </DialogActions>
      </form>
    </Dialog>
  );
};

/**
 * Context
 */
export const UserAddonChangeDialogContext = DialogContext<{ user: User }>(
  (props) => <UserAddonChangeDialog {...props} />
);
