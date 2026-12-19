import type React from "react";
import { SPINNER_LABEL_CLASSES } from "../styles/spinner.classes";

export const getSpinnerLabel = (label: string | undefined): React.ReactNode => {
  if (label === undefined) return null;

  return <span className={SPINNER_LABEL_CLASSES}>{label}</span>;
};
