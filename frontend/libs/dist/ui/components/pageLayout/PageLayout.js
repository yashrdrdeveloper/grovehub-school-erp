import { jsx as _jsx } from "react/jsx-runtime";
import { Container } from "../container/Container";
import { cn } from "../../helpers/cn";
import { PAGE_LAYOUT_CLASSES } from "./styles/pageLayout.classes";
export const PageLayout = (props) => {
    const { children, className, width = "lg", ...rest } = props;
    return _jsx("main", { className: cn(PAGE_LAYOUT_CLASSES, className), ...rest, children: _jsx(Container, { width: width, children: children }) });
};
