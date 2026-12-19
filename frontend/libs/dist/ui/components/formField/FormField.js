import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { useId } from "react";
import { Label } from "../label/Label";
import { Stack } from "../stack/Stack";
import { TEXT_TONE, Text } from "../text";
import { FormFieldContext } from "./helpers/formFieldContext";
import { FORM_FIELD_ERROR_CLASSES, FORM_FIELD_REQUIRED_MARKER_CLASSES } from "./styles/formField.classes";
export const FormField = (props) => {
    const { children, className, description, error, label, required = false } = props;
    const id = useId();
    const context = { id, descriptionId: `${id}-description`, errorId: `${id}-error`, required, hasError: Boolean(error) };
    let requiredMarker;
    let supportingText;
    if (required)
        requiredMarker = _jsx("span", { "aria-hidden": "true", className: FORM_FIELD_REQUIRED_MARKER_CLASSES, children: " *" });
    if (error)
        supportingText = _jsx(FormFieldError, { id: context.errorId, children: error });
    else if (description)
        supportingText = _jsx(FormFieldDescription, { id: context.descriptionId, children: description });
    return (_jsx(FormFieldContext.Provider, { value: context, children: _jsxs(Stack, { className: className, gap: "xs", children: [_jsxs(Label, { htmlFor: id, children: [label, requiredMarker] }), children, supportingText] }) }));
};
const FormFieldError = (props) => {
    const { children, id } = props;
    return _jsx(Text, { id: id, role: "alert", tone: TEXT_TONE.PRIMARY, className: FORM_FIELD_ERROR_CLASSES, children: children });
};
const FormFieldDescription = (props) => {
    const { children, id } = props;
    return _jsx(Text, { id: id, tone: TEXT_TONE.MUTE, children: children });
};
