import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../utils/cn";
import { LINK_CLASSES } from "./styles/link.classes";
import { getResolvedLinkRel, getResolvedLinkTarget } from "./helpers/link.attributes";
export const Link = (props) => {
    const { children, className, external = false, rel, target, ...rest } = props;
    const resolvedRel = getResolvedLinkRel(external, rel);
    const resolvedTarget = getResolvedLinkTarget(external, target);
    return (_jsx("a", { className: cn(LINK_CLASSES, className), rel: resolvedRel, target: resolvedTarget, ...rest, children: children }));
};
