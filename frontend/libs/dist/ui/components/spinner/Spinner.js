import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { LoaderCircle } from "lucide-react";
import { SPINNER_ICON_BASE_CLASSES, SPINNER_LABEL_CLASSES, SPINNER_SIZE_CLASSES, SPINNER_WRAPPER_CLASSES } from "./styles/spinner.classes";
export const Spinner = (props) => {
    const { label, size = "md" } = props;
    const spinnerLabel = getSpinnerLabel(label);
    const wrapperProps = { className: SPINNER_WRAPPER_CLASSES };
    if (label !== undefined)
        wrapperProps["aria-label"] = label;
    if (label !== undefined)
        wrapperProps.role = "status";
    return _jsxs("span", { ...wrapperProps, children: [_jsx(LoaderCircle, { "aria-hidden": "true", className: `${SPINNER_SIZE_CLASSES[size]} ${SPINNER_ICON_BASE_CLASSES}` }), spinnerLabel] });
};
const getSpinnerLabel = (label) => {
    if (label === undefined)
        return undefined;
    return _jsx("span", { className: SPINNER_LABEL_CLASSES, children: label });
};
