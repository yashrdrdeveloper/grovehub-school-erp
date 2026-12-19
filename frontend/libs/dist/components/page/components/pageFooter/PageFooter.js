import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import { PAGE_FOOTER_CLASSES } from "./styles/pageFooter.classes";
export const PageFooter = (props) => {
    const { children, className, ...rest } = props;
    return (_jsx(Container, { className: cn(PAGE_FOOTER_CLASSES, className), type: CONTAINER_TYPE.SECTION, ...rest, children: children }));
};
