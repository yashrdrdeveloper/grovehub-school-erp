import { jsx as _jsx } from "react/jsx-runtime";
import { TEXT_AS, TEXT_SIZE, TEXT_TONE, Text } from "../../../text";
export const SelectGroupHeading = (props) => {
    const { children } = props;
    return (_jsx(Text, { as: TEXT_AS.PARAGRAPH, size: TEXT_SIZE.SMALL, tone: TEXT_TONE.MUTE, children: children }));
};
