import type React from "react";
import type { FormProps } from "./types/form.props";
import { cn } from "../../helpers/cn";
import { FORM_CLASSES } from "./styles/form.classes";

export const Form = (props: FormProps): React.JSX.Element => {
  const { children, className, ...rest } = props;
  return <form className={cn(FORM_CLASSES, className)} {...rest}>{children}</form>;
};
