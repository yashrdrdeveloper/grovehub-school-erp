import { LoaderCircle } from "lucide-react";
import type React from "react";

import { BUTTON_LOADING_ICON_CLASSES } from "./styles/buttonLoadingIndicator.classes";
import type { ButtonLoadingIndicatorProps } from "./types/buttonLoadingIndicator.props";

export const ButtonLoadingIndicator: React.FC<ButtonLoadingIndicatorProps> = (props) => {
  const { loading } = props;

  if (!loading) return null;
  return <LoaderCircle aria-hidden="true" className={BUTTON_LOADING_ICON_CLASSES} />;
};
