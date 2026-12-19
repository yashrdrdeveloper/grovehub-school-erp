import { jsx as _jsx } from "react/jsx-runtime";
import { TEXT_TONE, Text } from "../../../../../text";
import { FORM_FIELD_ERROR_CLASSES } from "./styles/formFieldError.classes";
export const FormFieldError = (props) => {
    const { children, id } = props;
    return (_jsx(Text, { className: FORM_FIELD_ERROR_CLASSES, id: id, role: "alert", tone: TEXT_TONE.PRIMARY, children: children }));
};
