import type React from "react";
import type { IconProps } from "./types/icon.props";
import { ICON_SIZE } from "./constants/icon.size";

export const Icon = (props: IconProps): React.JSX.Element => {
  const { className, icon: IconComponent, label, size = "md" } = props;
  const iconProps: React.ComponentProps<typeof IconComponent> = { "aria-label": label, className, size: ICON_SIZE[size], strokeWidth: 1.75 };
  if (label === undefined) iconProps["aria-hidden"] = true;
  return <IconComponent {...iconProps} />;
};
