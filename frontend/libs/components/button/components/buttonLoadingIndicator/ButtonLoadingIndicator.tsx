import { LoaderCircle } from "lucide-react";
import type React from "react";
import { cn } from "../../../../utils/cn";
import { BUTTON_LOADING_ICON_CLASSES } from "./styles/buttonLoadingIndicator.classes";
import type { ButtonLoadingIndicatorProps } from "./types/buttonLoadingIndicator.props";

export const ButtonLoadingIndicator: React.FC<ButtonLoadingIndicatorProps> = (
  props,
) => {
  const { className } = props;

  return (
    <LoaderCircle
      aria-hidden="true"
      className={cn(BUTTON_LOADING_ICON_CLASSES, className)}
    />
  );
};
