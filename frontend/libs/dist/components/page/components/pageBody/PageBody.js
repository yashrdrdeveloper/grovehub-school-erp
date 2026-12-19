import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import { PAGE_BODY_CLASSES } from "./styles/pageBody.classes";
export const PageBody = (props) => {
    const { children, className, ...rest } = props;
    return (_jsx(Container, { className: cn(PAGE_BODY_CLASSES, className), type: CONTAINER_TYPE.SECTION, ...rest, children: children }));
};
