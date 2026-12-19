import type React from "react";
import { cn } from "../../utils/cn";
import { FORM_CLASSES } from "./styles/form.classes";
import type { FormProps } from "./types/form.props";

export const Form: React.FC<FormProps> = (props) => {
  const { children, className, ...formProps } = props;

  return (
    <form className={cn(FORM_CLASSES, className)} {...formProps}>
      {children}
    </form>
  );
};
