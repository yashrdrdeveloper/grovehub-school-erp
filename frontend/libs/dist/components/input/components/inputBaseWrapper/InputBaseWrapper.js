import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { cn } from "../../../../utils/cn";
import { CopyButton } from "../../../copyButton";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { INPUT_CLEAR_LABEL } from "../../constants/input.text";
import { InputAdornment } from "../inputAdornment";
import { InputClearAction } from "../inputClearAction";
import { INPUT_TEMPLATE_ACTIONS_CLASSES, INPUT_TEMPLATE_WRAPPER_CLASSES } from "../../templates/inputTemplate/styles/inputTemplate.classes";
export const InputBaseWrapper = (props) => {
    const { ariaInvalid, children, className, clearable = false, copyEnabled = false, copyValue = "", deviceConfig, disabled = false, invalid = false, onClear, prefix, size = CONTROL_SIZE.MD, suffix } = props;
    const effectiveInvalid = invalid || ariaInvalid === true || ariaInvalid === "true";
    const wrapperClassName = cn(INPUT_TEMPLATE_WRAPPER_CLASSES, deviceConfig.wrapperClassName, className);
    const clearLabel = __(INPUT_CLEAR_LABEL);
    return (_jsxs("div", { "aria-invalid": effectiveInvalid, className: wrapperClassName, "data-disabled": disabled, "data-size": size, "data-slot": "input-control", children: [_jsx(InputAdornment, { children: prefix }), children, _jsxs("div", { className: INPUT_TEMPLATE_ACTIONS_CLASSES, children: [_jsx(InputAdornment, { children: suffix }), copyEnabled && _jsx(CopyButton, { disabled: disabled, value: copyValue }), _jsx(InputClearAction, { clearable: clearable, disabled: disabled, label: clearLabel, onClear: onClear })] })] }));
};
