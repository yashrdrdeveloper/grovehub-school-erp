import { jsx as _jsx } from "react/jsx-runtime";
import { useCallback } from "react";
import { NumericInput } from "../numericInput/NumericInput";
import { getNumberInputProps } from "./helpers/numberInput.props";
export const NumberInput = (rendererProps) => {
    const { deviceConfig, inputProps, inputRef } = rendererProps;
    const numberProps = getNumberInputProps(inputProps);
    const formatValue = useCallback((value) => getFormattedNumber(value, numberProps?.formatOptions), [numberProps?.formatOptions]);
    if (numberProps === undefined)
        return null;
    return _jsx(NumericInput, { deviceConfig: deviceConfig, formatValue: formatValue, inputProps: numberProps, inputRef: inputRef });
};
