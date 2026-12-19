import type React from "react";
import type { InputTemplateDeviceConfig } from "../../../templates/inputTemplate/helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
import type { CurrencyInputProps, NumberInputProps } from "../../../types/input.props";
export type NumericInputProps = {
    inputProps: NumberInputProps | CurrencyInputProps;
    inputRef: React.ForwardedRef<HTMLInputElement>;
    deviceConfig: InputTemplateDeviceConfig;
    formatValue: (value: number) => string;
};
