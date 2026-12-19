import type React from "react";
import { Button } from "../../../../../../../button/Button";
import { getDropdownActionConfig } from "../../../../../../helpers/dropdown.action";
import { DROPDOWN_ACTION_BUTTON_CLASSES } from "../../../../../../styles/dropdown.itemClasses";
import type { DropdownSheetActionProps } from "./types/dropdownSheetAction.props";

export const DropdownSheetAction = (props: DropdownSheetActionProps): React.JSX.Element => {
  const { action, onClose } = props;
  const actionConfig = getDropdownActionConfig(action);

  const handleSelect = (): void => {
    action.onSelect();
    onClose();
  };

  return (
    <Button
      className={DROPDOWN_ACTION_BUTTON_CLASSES}
      disabled={action.disabled}
      fullWidth
      onClick={handleSelect}
      variant={actionConfig.buttonVariant}
    >
      {action.label}
    </Button>
  );
};
