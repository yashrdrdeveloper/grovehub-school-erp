import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { SECTION_CLASSES } from "./styles/section.classes";
export const Section = (props) => {
    const { children, className, label, ...rest } = props;
    return _jsx("section", { "aria-label": label, className: cn(SECTION_CLASSES, className), ...rest, children: children });
};
