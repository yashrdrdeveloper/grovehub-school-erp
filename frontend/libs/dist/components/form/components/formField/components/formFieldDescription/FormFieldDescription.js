import { jsx as _jsx } from "react/jsx-runtime";
import { TEXT_TONE, Text } from "../../../../../text";
export const FormFieldDescription = (props) => {
    const { children, id } = props;
    return (_jsx(Text, { id: id, tone: TEXT_TONE.MUTE, children: children }));
};
