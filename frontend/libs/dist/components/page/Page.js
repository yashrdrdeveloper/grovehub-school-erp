import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../utils/cn";
import { Container } from "../container";
import { PageBody } from "./components/pageBody";
import { PageFooter } from "./components/pageFooter";
import { PageHeader } from "./components/pageHeader";
import { PAGE_CLASSES } from "./styles/page.classes";
const PageRoot = (props) => {
    const { children, className, width = "lg", ...rest } = props;
    return (_jsx("main", { className: cn(PAGE_CLASSES, className), ...rest, children: _jsx(Container, { width: width, children: children }) }));
};
export const Page = Object.assign(PageRoot, {
    Header: PageHeader,
    Body: PageBody,
    Footer: PageFooter,
});
