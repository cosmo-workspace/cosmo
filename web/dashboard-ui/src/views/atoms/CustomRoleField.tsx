import { Add, ExpandLess } from "@mui/icons-material";
import { Box, IconButton, TextField, Typography } from "@mui/material";
import React, { useState } from "react";

/**
 * "Add Custom Role" of the dialogs of the users: a field to add a role which is not in the chips of the roles.
 * Enter adds the role too, without submitting the form of the dialog.
 * A role which is already in the chips selects its chip.
 */
export const CustomRoleField: React.FC<{
  /** the roles of the chips */
  roles: string[];
  /** add a chip of the new role, selected */
  onAdd: (role: string) => void;
  /** select the chip of the role at the index */
  onSelect: (index: number) => void;
}> = ({ roles, onAdd, onSelect }) => {
  const [open, setOpen] = useState(false);
  const [role, setRole] = useState("");

  const add = () => {
    if (!role) return;
    const index = roles.indexOf(role);
    if (index < 0) {
      onAdd(role);
    } else {
      onSelect(index);
    }
    setRole("");
  };

  return (
    <>
      <Box sx={{ display: "flex", alignItems: "center" }}>
        <Typography color="text.secondary" variant="caption">
          Add Custom Role
        </Typography>
        <IconButton
          size="small"
          aria-label="Add Custom Role"
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          {open ? <ExpandLess /> : <Add />}
        </IconButton>
      </Box>
      {open && (
        <TextField
          label="Custom Role"
          value={role}
          onChange={(e) => setRole(e.target.value)}
          onKeyDown={(e) => {
            // not while the input method is converting the text
            if (e.key !== "Enter" || e.nativeEvent.isComposing) return;
            e.preventDefault();
            add();
          }}
          slotProps={{
            input: {
              endAdornment: (
                <IconButton size="small" aria-label="Add" onClick={add}>
                  <Add />
                </IconButton>
              ),
            },
          }}
        />
      )}
    </>
  );
};
