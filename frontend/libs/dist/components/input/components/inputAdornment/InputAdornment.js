import { jsx as _jsx } from "react/jsx-runtime";
import { INPUT_ADORNMENT_CLASSES } from "../../styles/input.classes";
export const InputAdornment = (props) => {
    const { children } = props;
    if (!children) {
        return null;
    }
    return _jsx("span", { className: INPUT_ADORNMENT_CLASSES, children: children });
};
