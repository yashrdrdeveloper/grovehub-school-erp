import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../utils/cn";
import { FORM_CLASSES } from "./styles/form.classes";
export const Form = (props) => {
    const { children, className, ...formProps } = props;
    return (_jsx("form", { className: cn(FORM_CLASSES, className), ...formProps, children: children }));
};
