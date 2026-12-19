import type React from "react";
import type { LinkProps } from "./types/link.props";
import { cn } from "../../helpers/cn";
import { LINK_CLASSES } from "./styles/link.classes";

export const Link = (props: LinkProps): React.JSX.Element => {
  const { children, className, external = false, rel, target, ...rest } = props;
  let resolvedRel = rel;
  let resolvedTarget = target;
  if (external) {
    if (resolvedRel === undefined) resolvedRel = "noreferrer";
    if (resolvedTarget === undefined) resolvedTarget = "_blank";
  }
  return <a className={cn(LINK_CLASSES, className)} rel={resolvedRel} target={resolvedTarget} {...rest}>{children}</a>;
};
