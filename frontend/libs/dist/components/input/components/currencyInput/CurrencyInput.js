import { jsx as _jsx } from "react/jsx-runtime";
import { useCallback } from "react";
import { NumericInput } from "../numericInput/NumericInput";
import { getCurrencyInputProps } from "./helpers/currencyInput.props";
export const CurrencyInput = (rendererProps) => {
    const { deviceConfig, inputProps, inputRef } = rendererProps;
    const currencyProps = getCurrencyInputProps(inputProps);
    const formatValue = useCallback((value) => {
        if (currencyProps === undefined)
            return String(value);
        return getFormattedCurrency(value, { ...currencyProps.formatOptions, currency: currencyProps.currency });
    }, [currencyProps?.currency, currencyProps?.formatOptions]);
    if (currencyProps === undefined)
        return null;
    return _jsx(NumericInput, { deviceConfig: deviceConfig, formatValue: formatValue, inputProps: currencyProps, inputRef: inputRef });
};
