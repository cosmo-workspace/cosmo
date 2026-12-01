import { InputAdornment, TextField, TextFieldProps } from "@mui/material";
import React, { ReactNode } from "react";

export type TextFieldLabelProps = Omit<TextFieldProps, "focused|valiant"> & {
  startAdornmentIcon?: ReactNode;
};

export const TextFieldLabel: React.FC<TextFieldLabelProps> = ({
  slotProps,
  startAdornmentIcon,
  ...props
}) => {
  return (
    <TextField
      {...props}
      focused={false}
      variant="filled"
      slotProps={{
        ...slotProps,
        input: {
          ...slotProps?.input,
          readOnly: true,
          startAdornment: startAdornmentIcon && (
            <InputAdornment position="start">
              {startAdornmentIcon}
            </InputAdornment>
          ),
        },
        htmlInput: { ...slotProps?.htmlInput, tabIndex: -1 },
      }}
    />
  );
};
