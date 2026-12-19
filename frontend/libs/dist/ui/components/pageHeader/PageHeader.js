import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { Flex } from "../flex/Flex";
import { Heading } from "../heading/Heading";
import { Stack } from "../stack/Stack";
import { TEXT_TONE, Text } from "../text";
import { PAGE_HEADER_CLASSES, PAGE_HEADER_CONTENT_CLASSES } from "./styles/pageHeader.classes";
export const PageHeader = (props) => {
    const { actions, description, title } = props;
    let descriptionNode;
    if (description !== undefined)
        descriptionNode = _jsx(Text, { tone: TEXT_TONE.MUTE, children: description });
    return _jsxs(Flex, { align: "center", className: PAGE_HEADER_CLASSES, gap: "md", wrap: true, children: [_jsxs(Stack, { className: PAGE_HEADER_CONTENT_CLASSES, gap: "xs", children: [_jsx(Heading, { level: 1, children: title }), descriptionNode] }), actions] });
};
