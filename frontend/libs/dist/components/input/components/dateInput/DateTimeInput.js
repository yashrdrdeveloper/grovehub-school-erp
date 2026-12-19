import { jsx as _jsx } from "react/jsx-runtime";
import { InputBaseWrapper } from "../inputBaseWrapper";
import { INPUT_DEFAULT_DEBOUNCE_MS } from "../../constants/input.defaults";
import { useInputValues } from "../../hooks/useInputValues";
import { getInputNativeProps } from "../../helpers/input.nativeProps";
import { DateTimePicker } from "./components/dateTimePicker";
import { getDateTimePickerDisplayValue } from "./components/dateTimePicker/helpers/dateTimePicker.value";
import { getDateTimeInputProps } from "./helpers/dateInput.props";
export const DateTimeInput = (rendererProps) => {
    const { deviceConfig, inputProps, inputRef } = rendererProps;
    const dateTimeProps = getDateTimeInputProps(inputProps);
    const inputValues = useInputValues({
        debounceMs: dateTimeProps?.debounceMs ?? INPUT_DEFAULT_DEBOUNCE_MS,
        defaultValue: dateTimeProps?.defaultValue,
        isDebounced: dateTimeProps?.isDebounced,
        onDebouncedValueChange: dateTimeProps?.onDebouncedValueChange,
        onValueChange: dateTimeProps?.onValueChange,
        value: dateTimeProps?.value,
    });
    if (dateTimeProps === undefined) {
        return null;
    }
    const { "aria-invalid": ariaInvalid, clearable, className, copyEnabled, copyValue, disabled, invalid, maxDate, minDate, onClear, prefix, readOnly, required, size, suffix, } = dateTimeProps;
    const nativeProps = getInputNativeProps(dateTimeProps);
    const displayValue = getDateTimePickerDisplayValue(inputValues.value);
    const handleValueChange = (value) => inputValues.setValue(value);
    const handleClear = () => {
        inputValues.clearValue();
        onClear?.();
    };
    return (_jsx(InputBaseWrapper, { ariaInvalid: ariaInvalid, className: className, clearable: clearable, copyEnabled: copyEnabled, copyValue: copyValue ?? displayValue, deviceConfig: deviceConfig, disabled: disabled, invalid: invalid, onClear: handleClear, prefix: prefix, size: size, suffix: suffix, children: _jsx(DateTimePicker, { ...nativeProps, deviceConfig: deviceConfig, disabled: disabled, maxDate: maxDate, minDate: minDate, onValueChange: handleValueChange, readOnly: readOnly, inputRef: inputRef, required: required, value: inputValues.value }) }));
};
