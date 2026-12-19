import type React from "react";
import type { InputTemplateDeviceConfig } from "../helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
import type { InputProps } from "../../../types/input.props";
export interface InputRendererProps {
    inputProps: InputProps;
    inputRef: React.ForwardedRef<HTMLInputElement>;
    deviceConfig: InputTemplateDeviceConfig;
}
