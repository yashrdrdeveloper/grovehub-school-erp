import { jsx as _jsx } from "react/jsx-runtime";
import { FORM_FIELD_REQUIRED_MARKER_CLASSES } from "./styles/formFieldRequiredMarker.classes";
export const FormFieldRequiredMarker = (props) => {
    const { required } = props;
    if (!required) {
        return null;
    }
    return (_jsx("span", { "aria-hidden": "true", className: FORM_FIELD_REQUIRED_MARKER_CLASSES, children: " *" }));
};
