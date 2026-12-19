import type React from "react";
import { LoaderCircle } from "lucide-react";
import { cn } from "../../utils/cn";
import { SPINNER_DEFAULT_SIZE } from "./constants/spinner.defaults";
import { getSpinnerAccessibilityProps } from "./helpers/spinner.accessibility";
import { getSpinnerLabel } from "./helpers/spinner.components";
import { SPINNER_ICON_CLASSES, SPINNER_SIZE_CLASSES, SPINNER_WRAPPER_CLASSES } from "./styles/spinner.classes";
import type { SpinnerProps } from "./types/spinner.props";

export const Spinner: React.FC<SpinnerProps> = (props) => {
  const { className, label, size = SPINNER_DEFAULT_SIZE, ...rest } = props;
  const accessibilityProps = getSpinnerAccessibilityProps(label);
  const spinnerLabel = getSpinnerLabel(label);

  return (
    <span className={cn(SPINNER_WRAPPER_CLASSES, className)} {...accessibilityProps} {...rest}>
      <LoaderCircle aria-hidden="true" className={cn(SPINNER_ICON_CLASSES, SPINNER_SIZE_CLASSES[size])} />
      {spinnerLabel}
    </span>
  );
};
