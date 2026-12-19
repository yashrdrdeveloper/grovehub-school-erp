import type React from "react";
import type { InputTemplateDeviceConfig } from "../../../../../templates/inputTemplate/helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
export interface DateTimePickerProps extends Omit<React.ComponentProps<"input">, "type" | "value" | "onChange"> {
    deviceConfig: InputTemplateDeviceConfig;
    inputRef: React.ForwardedRef<HTMLInputElement>;
    value: number | undefined;
    minDate?: number | undefined;
    maxDate?: number | undefined;
    onValueChange: (value: number | undefined) => void;
}
