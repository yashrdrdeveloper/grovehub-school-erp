import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { LINK_CLASSES } from "./styles/link.classes";
export const Link = (props) => {
    const { children, className, external = false, rel, target, ...rest } = props;
    let resolvedRel = rel;
    let resolvedTarget = target;
    if (external) {
        if (resolvedRel === undefined)
            resolvedRel = "noreferrer";
        if (resolvedTarget === undefined)
            resolvedTarget = "_blank";
    }
    return _jsx("a", { className: cn(LINK_CLASSES, className), rel: resolvedRel, target: resolvedTarget, ...rest, children: children });
};
