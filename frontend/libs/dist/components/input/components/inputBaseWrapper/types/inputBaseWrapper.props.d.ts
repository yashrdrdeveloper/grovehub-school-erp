import type React from "react";
import type { ControlSize } from "../../../../constants/types/controlSize";
import type { InputTemplateDeviceConfig } from "../../../templates/inputTemplate/helpers/deviceConfig/config/types/inputTemplate.deviceConfig";
export interface InputBaseWrapperProps {
    children: React.ReactNode;
    deviceConfig: InputTemplateDeviceConfig;
    prefix?: React.ReactNode;
    suffix?: React.ReactNode;
    className?: string | undefined;
    disabled?: boolean | undefined;
    invalid?: boolean | undefined;
    ariaInvalid?: React.AriaAttributes["aria-invalid"] | undefined;
    size?: ControlSize | undefined;
    clearable?: boolean | undefined;
    onClear?: (() => void) | undefined;
    copyEnabled?: boolean | undefined;
    copyValue?: string | undefined;
}
