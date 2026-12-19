import { jsx as _jsx } from "react/jsx-runtime";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { INPUT_NATIVE_TEXT_TYPE } from "../../constants/input.nativeType";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { useInputValues } from "../../hooks/useInputValues";
import { formatNumericInputTypingValue, formatNumericInputValue, getNumericInputCopyValue, parseNumericInputValue } from "./helpers/numericInput.value";
import { InputBase } from "../inputBase";
import { InputBaseWrapper } from "../inputBaseWrapper";
export const NumericInput = (props) => {
    const { deviceConfig, formatValue, inputProps, inputRef } = props;
    const { "aria-invalid": ariaInvalid, clearable, className, copyEnabled, copyValue, debounceMs = INPUT_DEFAULT_DEBOUNCE_MS, defaultValue, disabled, isDebounced, invalid, onChange, onClear, onDebouncedValueChange, onValueChange, prefix, readOnly, required, size, suffix, value, } = inputProps;
    const inputValues = useInputValues({
        debounceMs,
        defaultValue,
        isDebounced,
        onDebouncedValueChange,
        onValueChange,
        value,
    });
    const [focused, setFocused] = useState(false);
    const [displayValue, setDisplayValue] = useState(() => formatNumericInputValue(inputValues.value, formatValue));
    const inputElementRef = useRef(null);
    const moveCaretToEndRef = useRef(false);
    const nativeProps = getInputNativeProps(inputProps);
    useEffect(() => {
        if (!focused)
            setDisplayValue(formatNumericInputValue(inputValues.value, formatValue));
    }, [focused, formatValue, inputValues.value]);
    useLayoutEffect(() => {
        if (!focused || !moveCaretToEndRef.current)
            return;
        const inputElement = inputElementRef.current;
        if (inputElement !== null)
            inputElement.setSelectionRange(displayValue.length, displayValue.length);
        moveCaretToEndRef.current = false;
    }, [displayValue, focused]);
    const setInputElementRef = (element) => {
        inputElementRef.current = element;
        if (typeof inputRef === "function")
            inputRef(element);
        else if (inputRef !== null)
            inputRef.current = element;
    };
    const handleChange = (event) => {
        const nextDisplayValue = event.currentTarget.value;
        const nextValue = parseNumericInputValue(nextDisplayValue);
        const nextFormattedValue = formatNumericInputTypingValue(nextValue, nextDisplayValue, formatValue);
        moveCaretToEndRef.current = true;
        setDisplayValue(nextFormattedValue);
        inputValues.setValue(nextValue);
        onChange?.(event);
    };
    const handleFocus = () => {
        setFocused(true);
        moveCaretToEndRef.current = true;
    };
    const handleBlur = () => {
        setFocused(false);
        setDisplayValue(formatNumericInputValue(parseNumericInputValue(displayValue), formatValue));
    };
    const handleClear = () => {
        inputValues.clearValue();
        setDisplayValue(formatNumericInputValue(defaultValue, formatValue));
        onClear?.();
    };
    return (_jsx(InputBaseWrapper, { ariaInvalid: ariaInvalid, className: className, clearable: clearable, copyEnabled: copyEnabled, copyValue: copyValue ?? getNumericInputCopyValue(inputValues.value), deviceConfig: deviceConfig, disabled: disabled, invalid: invalid, onClear: handleClear, prefix: prefix, size: size, suffix: suffix, children: _jsx(InputBase, { ...nativeProps, "aria-invalid": ariaInvalid, className: deviceConfig.fieldClassName, disabled: disabled, inputMode: "decimal", onBlur: handleBlur, onChange: handleChange, onFocus: handleFocus, readOnly: readOnly, ref: setInputElementRef, required: required, type: INPUT_NATIVE_TEXT_TYPE, value: displayValue }) }));
};
