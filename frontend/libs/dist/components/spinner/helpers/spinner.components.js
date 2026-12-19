import { jsx as _jsx } from "react/jsx-runtime";
import { SPINNER_LABEL_CLASSES } from "../styles/spinner.classes";
export const getSpinnerLabel = (label) => {
    if (label === undefined)
        return null;
    return _jsx("span", { className: SPINNER_LABEL_CLASSES, children: label });
};
