import { jsx as _jsx } from "react/jsx-runtime";
import { cn } from "../../helpers/cn";
import { LABEL_CLASSES } from "./styles/label.classes";
export const Label = (props) => {
    const { className, ...rest } = props;
    return _jsx("label", { className: cn(LABEL_CLASSES, className), ...rest });
};
