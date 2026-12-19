import type React from "react";
import { Eye, EyeOff } from "lucide-react";
import { Button, BUTTON_VARIANT } from "../../../../../button";
import { CONTROL_SIZE } from "../../../../../constants/controlSize";
import { getInputSecretToggleLabel } from "./helpers/inputSecretToggle.label";
import { INPUT_SECRET_ICON_CLASSES } from "../../../../styles/input.classes";
import type { InputSecretToggleProps } from "./types/inputSecretToggle.props";

export const SecretToggle: React.FC<InputSecretToggleProps> = (props) => {
  const { onToggle, visible } = props;
  const label = getInputSecretToggleLabel(visible);
  const icon = getSecretToggleIcon(visible);

  return (
    <Button
      aria-label={__(label)}
      aria-pressed={visible}
      iconOnly
      onClick={onToggle}
      size={CONTROL_SIZE.SM}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      {icon}
    </Button>
  );
};

const getSecretToggleIcon = (visible: boolean): React.ReactNode => {
  if (visible) return <EyeOff aria-hidden="true" className={INPUT_SECRET_ICON_CLASSES} />;
  return <Eye aria-hidden="true" className={INPUT_SECRET_ICON_CLASSES} />;
};
