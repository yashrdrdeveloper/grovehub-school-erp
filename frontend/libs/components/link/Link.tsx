import type React from "react";
import type { LinkProps } from "./types/link.props";
import { cn } from "../../utils/cn";
import { LINK_CLASSES } from "./styles/link.classes";
import { getResolvedLinkRel, getResolvedLinkTarget } from "./helpers/link.attributes";

export const Link = (props: LinkProps): React.JSX.Element => {
  const { children, className, external = false, rel, target, ...rest } = props;
  const resolvedRel = getResolvedLinkRel(external, rel);
  const resolvedTarget = getResolvedLinkTarget(external, target);

  return (
    <a className={cn(LINK_CLASSES, className)} rel={resolvedRel} target={resolvedTarget} {...rest}>
      {children}
    </a>
  );
};
