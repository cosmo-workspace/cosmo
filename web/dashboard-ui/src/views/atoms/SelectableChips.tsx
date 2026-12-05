import { Check } from "@mui/icons-material";
import { Chip, ChipProps, ChipTypeMap } from "@mui/material";
import { forwardRef, useState } from "react";
import {
  FieldValues,
  UseControllerProps,
  useController,
} from "react-hook-form";

type toggleChipProps = {
  variant: ChipTypeMap["props"]["variant"];
  onClick?: () => void;
} & ChipProps;

type FormSelectableChipProps<T extends FieldValues> = UseControllerProps<T> &
  ChipProps;

// typed with the values of the form: Control<T> of a form is not assignable to Control<any>
export const FormSelectableChip = forwardRef(
  (props: FormSelectableChipProps<FieldValues>, ref) => {
    const { field } = useController(props);

    return (
      <SelectableChip
        checked={Boolean(field.value)}
        onChecked={field.onChange}
        onBlur={field.onBlur}
        {...props}
      />
    );
  }
) as <T extends FieldValues>(
  props: FormSelectableChipProps<T> & { ref?: React.Ref<unknown> }
) => React.ReactElement;

export const SelectableChip: React.FC<
  { checked?: boolean; onChecked?: (...event: any[]) => void } & ChipProps
> = ({ onChecked, ...props }) => {
  const [mouseovered, setMouseovered] = useState(false);

  const [checked, setChecked] = useState<boolean>(
    props.defaultChecked || false
  );

  if (props.checked !== undefined && props.checked !== checked) {
    setChecked(props.checked);
  }

  const toggleChecked = () => {
    setChecked(!checked);
    onChecked && onChecked(!checked);
  };

  const unCheckedChipProps: toggleChipProps = {
    variant: "outlined",
    onClick: toggleChecked,
  };
  const checkedChipProps: toggleChipProps = {
    variant: "filled",
    onClick: toggleChecked,
    onDelete: toggleChecked,
    deleteIcon: <Check />,
  };
  const checkedChipPropsMouseovered: toggleChipProps = {
    variant: "filled",
    onClick: toggleChecked,
    onDelete: toggleChecked,
  };

  return (
    <Chip
      {...(checked
        ? mouseovered
          ? checkedChipPropsMouseovered
          : checkedChipProps
        : unCheckedChipProps)}
      onMouseEnter={() => {
        setMouseovered(true);
      }}
      onMouseLeave={() => {
        setMouseovered(false);
      }}
      {...props}
    />
  );
};
