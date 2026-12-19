import type React from "react";
import { cn } from "../../helpers/cn";
import { LABEL_CLASSES } from "./styles/label.classes";
import type { LabelProps } from "./types/label.props";

export const Label: React.FC<LabelProps> = (props) => {
  const { className, ...rest } = props;
  return <label className={cn(LABEL_CLASSES, className)} {...rest} />;
};
