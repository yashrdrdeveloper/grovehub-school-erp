import { LoaderCircle } from "lucide-react";
import type React from "react";
import type { SpinnerProps } from "./types/spinner.props";
import { SPINNER_ICON_BASE_CLASSES, SPINNER_LABEL_CLASSES, SPINNER_SIZE_CLASSES, SPINNER_WRAPPER_CLASSES } from "./styles/spinner.classes";

export const Spinner = (props: SpinnerProps): React.JSX.Element => {
  const { label, size = "md" } = props;
  const spinnerLabel = getSpinnerLabel(label);
  const wrapperProps: React.ComponentProps<"span"> = { className: SPINNER_WRAPPER_CLASSES };
  if (label !== undefined) wrapperProps["aria-label"] = label;
  if (label !== undefined) wrapperProps.role = "status";
  return <span {...wrapperProps}><LoaderCircle aria-hidden="true" className={`${SPINNER_SIZE_CLASSES[size]} ${SPINNER_ICON_BASE_CLASSES}`} />{spinnerLabel}</span>;
};

const getSpinnerLabel = (label: string | undefined): React.ReactNode => {
  if (label === undefined) return undefined;
  return <span className={SPINNER_LABEL_CLASSES}>{label}</span>;
};
