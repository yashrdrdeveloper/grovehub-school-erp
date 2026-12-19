import type React from "react";
import { cn } from "../../utils/cn";
import { CODE_BASE_CLASSES } from "./styles/code.classes";
import type { CodeProps } from "./types/code.props";

export const Code: React.FC<CodeProps> = (props) => {
  const { children, className, ...rest } = props;

  return (
    <pre className={cn(CODE_BASE_CLASSES, className)} {...rest}>
      <code>{children}</code>
    </pre>
  );
};
