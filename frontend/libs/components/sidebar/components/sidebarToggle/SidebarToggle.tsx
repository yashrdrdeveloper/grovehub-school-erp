import type React from "react";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { getSidebarToggleProps } from "./helpers/sidebarToggle.components";
import type { SidebarToggleProps } from "./types/sidebarToggle.props";

export const SidebarToggle: React.FC<SidebarToggleProps> = (props) => {
  const { className, onToggle } = props;
  if (onToggle === undefined) return null;
  const toggleProps = getSidebarToggleProps(props);

  return (
    <Button
      aria-label={toggleProps.label}
      className={className}
      iconOnly
      onClick={onToggle}
      size={CONTROL_SIZE.MD}
      type="button"
      variant={BUTTON_VARIANT.GHOST}
    >
      {toggleProps.icon}
    </Button>
  );
};
