import { Visibility, VisibilityOff, VpnKey } from "@mui/icons-material";
import {
  IconButton,
  InputAdornment,
  TextField,
  TextFieldProps,
} from "@mui/material";
import React, { useState } from "react";

export const PasswordTextField: React.FC<TextFieldProps> = ({
  type,
  ...props
}) => {
  const [isPassShow, setIsPassShow] = useState(false);

  return (
    <TextField
      {...props}
      type={isPassShow ? "text" : "password"}
      slotProps={{
        input: {
          startAdornment: (
            <InputAdornment position="start">
              <VpnKey />
            </InputAdornment>
          ),
          endAdornment: (
            <InputAdornment position="end">
              <IconButton
                tabIndex={-1}
                aria-label="Show password while pressed"
                onPointerDown={() => {
                  setIsPassShow(true);
                }}
                onPointerUp={() => {
                  setIsPassShow(false);
                }}
                onPointerOut={() => {
                  setIsPassShow(false);
                }}
              >
                {isPassShow ? <Visibility /> : <VisibilityOff />}
              </IconButton>
            </InputAdornment>
          ),
        },
      }}
    />
  );
};
