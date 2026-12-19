import type React from "react";
import { useCallback } from "react";
import { NumericInput } from "../numericInput/NumericInput";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { getCurrencyInputProps } from "./helpers/currencyInput.props";

export const CurrencyInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const currencyProps = getCurrencyInputProps(inputProps);
  const formatValue = useCallback(
    (value: number): string => {
      if (currencyProps === undefined) return String(value);
      return getFormattedCurrency(value, { ...currencyProps.formatOptions, currency: currencyProps.currency });
    },
    [currencyProps?.currency, currencyProps?.formatOptions],
  );

  if (currencyProps === undefined) return null;

  return <NumericInput deviceConfig={deviceConfig} formatValue={formatValue} inputProps={currencyProps} inputRef={inputRef} />;
};
