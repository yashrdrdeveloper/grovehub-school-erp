import type React from "react";
import { useCallback } from "react";
import { NumericInput } from "../numericInput/NumericInput";
import type { InputRendererProps } from "../../templates/inputTemplate/types/inputRenderer.props";
import { getNumberInputProps } from "./helpers/numberInput.props";

export const NumberInput: React.FC<InputRendererProps> = (rendererProps) => {
  const { deviceConfig, inputProps, inputRef } = rendererProps;
  const numberProps = getNumberInputProps(inputProps);
  const formatValue = useCallback(
    (value: number): string => getFormattedNumber(value, numberProps?.formatOptions),
    [numberProps?.formatOptions],
  );

  if (numberProps === undefined) return null;

  return <NumericInput deviceConfig={deviceConfig} formatValue={formatValue} inputProps={numberProps} inputRef={inputRef} />;
};
