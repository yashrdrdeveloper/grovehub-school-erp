import { jsx as _jsx, jsxs as _jsxs } from "react/jsx-runtime";
import { X } from "lucide-react";
import filter from "lodash/filter";
import { forwardRef, useContext } from "react";
import { Input as InputPrimitive } from "./components/inputBase/InputBase";
import { cn } from "../../helpers/cn";
import { FormFieldContext } from "../formField/helpers/formFieldContext";
import { __ } from "../../../i18n/translate";
import { INPUT_ADORNED_SURFACE_CLASSES, INPUT_ADORNED_WRAPPER_CLASSES, INPUT_ADORNMENT_CLASSES, INPUT_CLEAR_ACTION_CLASSES, INPUT_CLEAR_ICON_CLASSES, INPUT_DISABLED_CLASSES, INPUT_INVALID_CLASSES, INPUT_PREFIX_PADDING_CLASSES, INPUT_SUFFIX_PADDING_CLASSES, INPUT_SURFACE_CLASSES } from "./styles/input.classes";
export const Input = forwardRef((props, ref) => {
    const { clearable = false, className, invalid = false, onClear, prefix, size = "md", suffix, ...rest } = props;
    const field = useContext(FormFieldContext);
    let fieldErrorId;
    if (field?.hasError)
        fieldErrorId = field.errorId;
    const describedBy = filter([rest["aria-describedby"], field?.descriptionId, fieldErrorId], (value) => value !== undefined && value !== "").join(" ") || undefined;
    const effectiveInvalid = invalid || Boolean(field?.hasError);
    const input = (_jsx(InputPrimitive, { "aria-describedby": describedBy, "aria-invalid": effectiveInvalid || undefined, className: cn(INPUT_SURFACE_CLASSES, prefix && INPUT_PREFIX_PADDING_CLASSES, (suffix || clearable) && INPUT_SUFFIX_PADDING_CLASSES, (prefix || suffix || clearable) && INPUT_ADORNED_SURFACE_CLASSES, className), "data-size": size, id: rest.id ?? field?.id, ref: ref, required: rest.required ?? field?.required, ...rest }));
    if (!prefix && !suffix && !clearable)
        return input;
    let prefixNode;
    let suffixNode;
    let clearAction;
    if (prefix)
        prefixNode = _jsx("span", { className: INPUT_ADORNMENT_CLASSES, children: prefix });
    if (suffix)
        suffixNode = _jsx("span", { className: INPUT_ADORNMENT_CLASSES, children: suffix });
    if (clearable && onClear !== undefined)
        clearAction = _jsx(InputClearAction, { onClear: onClear });
    return (_jsxs("div", { className: cn(INPUT_ADORNED_WRAPPER_CLASSES, effectiveInvalid && INPUT_INVALID_CLASSES, props.disabled && INPUT_DISABLED_CLASSES), children: [prefixNode, input, clearAction, suffixNode] }));
});
Input.displayName = "Input";
const InputClearAction = (props) => {
    const { onClear } = props;
    return _jsx("button", { "aria-label": __("Clear field"), className: INPUT_CLEAR_ACTION_CLASSES, onClick: onClear, type: "button", children: _jsx(X, { "aria-hidden": "true", className: INPUT_CLEAR_ICON_CLASSES }) });
};
