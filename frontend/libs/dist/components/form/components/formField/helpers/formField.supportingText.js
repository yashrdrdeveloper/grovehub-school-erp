import { jsx as _jsx } from "react/jsx-runtime";
import { FormFieldDescription } from "../components/formFieldDescription";
import { FormFieldError } from "../components/formFieldError";
export const getFormFieldSupportingTextConfig = (props) => {
    const { description, error, id } = props;
    if (error) {
        const errorId = `${id}-error`;
        return {
            descriptionId: "",
            errorId,
            content: _jsx(FormFieldError, { id: errorId, children: error }),
        };
    }
    if (description) {
        const descriptionId = `${id}-description`;
        return {
            descriptionId,
            errorId: "",
            content: _jsx(FormFieldDescription, { id: descriptionId, children: description }),
        };
    }
    return { descriptionId: "", errorId: "", content: null };
};
