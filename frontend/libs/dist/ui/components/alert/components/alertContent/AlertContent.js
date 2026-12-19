import { jsx as _jsx, Fragment as _Fragment, jsxs as _jsxs } from "react/jsx-runtime";
import { AlertDescription } from "../alertDescription/AlertDescription";
import { AlertTitle } from "../alertTitle/AlertTitle";
export const AlertContent = (props) => {
    const { description, title } = props;
    if (title === undefined || title === null || title === false)
        return _jsx(AlertDescription, { children: description });
    return _jsxs(_Fragment, { children: [_jsx(AlertTitle, { children: title }), _jsx(AlertDescription, { children: description })] });
};
