import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { FORM_CLASSES } from "./styles/form.classes";
export const Form = (props) => {
    const { children, className, ...rest } = props;
    return _jsx("form", { className: cn(FORM_CLASSES, className), ...rest, children: children });
};
