import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { HEADING_BASE_CLASSES, HEADING_LEVEL_CLASSES } from "./styles/heading.classes";
const HEADING_TAGS = { 1: "h1", 2: "h2", 3: "h3", 4: "h4", 5: "h5", 6: "h6" };
export const Heading = (props) => {
    const { children, className, level, ...rest } = props;
    const classes = cn(HEADING_BASE_CLASSES, HEADING_LEVEL_CLASSES[level], className);
    const Tag = HEADING_TAGS[level];
    return _jsx(Tag, { className: classes, ...rest, children: children });
};
