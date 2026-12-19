import type React from "react";
import type { ControlSize } from "../../../../../../constants/types/controlSize";
import type { InputTemplateDeviceConfig } from "../../../../../../input/templates/inputTemplate/helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
export interface TimePickerProps extends Omit<React.ComponentProps<"input">, "prefix" | "size" | "suffix" | "type" | "value"> {
    deviceConfig: InputTemplateDeviceConfig;
    inputRef?: React.Ref<HTMLInputElement> | undefined;
    value: string;
    size?: ControlSize | undefined;
    clearable?: boolean | undefined;
    copyEnabled?: boolean | undefined;
    copyValue?: string | undefined;
    invalid?: boolean | undefined;
    onClear?: (() => void) | undefined;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    onValueChange: (value: string) => void;
}
