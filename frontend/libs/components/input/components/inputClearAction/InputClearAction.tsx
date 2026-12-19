import type React from "react";
import { X } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { INPUT_CLEAR_ICON_CLASSES } from "../../styles/input.classes";
import type { InputClearActionProps } from "./types/inputClearAction.props";

export const InputClearAction: React.FC<InputClearActionProps> = (props) => {
  const { clearable, disabled, label, onClear } = props;

  if (!clearable || onClear === undefined) {
    return null;
  }

  return (
    <Button
      aria-label={label}
      disabled={disabled}
      iconOnly
      onClick={onClear}
      size={CONTROL_SIZE.SM}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      <X aria-hidden="true" className={INPUT_CLEAR_ICON_CLASSES} />
    </Button>
  );
};
