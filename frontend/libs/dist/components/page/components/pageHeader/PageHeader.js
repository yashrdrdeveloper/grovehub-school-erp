import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { Container } from "../../../container";
import { CONTAINER_TYPE } from "../../../container/constants/container.type";
import { Text, TEXT_AS, TEXT_TONE } from "../../../text";
import { PAGE_HEADER_CLASSES, PAGE_HEADER_CONTENT_CLASSES } from "./styles/pageHeader.classes";
export const PageHeader = (props) => {
    const { actions, children, className, description, title, ...rest } = props;
    const hasHeading = title !== undefined || description !== undefined;
    return (_jsxs(Container, { align: "center", className: cn(PAGE_HEADER_CLASSES, className), gap: "md", type: CONTAINER_TYPE.FLEX, wrap: true, ...rest, children: [children, hasHeading && (_jsxs(Container, { className: PAGE_HEADER_CONTENT_CLASSES, gap: "xs", type: CONTAINER_TYPE.STACK, children: [title !== undefined && _jsx(Text, { as: TEXT_AS.H1, children: title }), description !== undefined && _jsx(Text, { tone: TEXT_TONE.MUTE, children: description })] })), actions] }));
};
