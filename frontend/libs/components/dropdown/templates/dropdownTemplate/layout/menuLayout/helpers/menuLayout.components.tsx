import type React from "react";
import { DropdownMenuItem } from "../../../../../components/dropdownMenu";
import { getDropdownActionConfig } from "../../../../../helpers/dropdown.action";
import type { DropdownAction } from "../../../../../types/dropdown.props";
import type { RenderAction } from "./types/menuLayout.components";

export const renderAction: RenderAction = (action: DropdownAction): React.JSX.Element => {
  const { disabled, id, label, onSelect } = action;
  const { menuItemClassName } = getDropdownActionConfig(action);

  return (
    <DropdownMenuItem
      className={menuItemClassName}
      disabled={disabled}
      key={id}
      onSelect={onSelect}
    >
      {label}
    </DropdownMenuItem>
  );
};
