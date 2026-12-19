import type React from "react";
import type { LucideIcon } from "lucide-react";
import type { IconSize } from "../../../../../../constants/types/icon.size";
import type { IconType } from "../../../../../../constants/types/icon.type";
import type { IconTemplateDeviceConfig } from "../../../deviceConfig/config/types/iconTemplate.deviceConfig";
export interface IconTemplateTypeConfigInput {
    className: string | undefined;
    deviceConfig: IconTemplateDeviceConfig;
    icon: LucideIcon;
    iconType: IconType;
    label: string | undefined;
    restProps: Omit<React.ComponentProps<LucideIcon>, "aria-hidden" | "aria-label" | "fill" | "size" | "strokeWidth">;
    size: IconSize;
}
export interface IconTemplateTypeConfig {
    renderer: LucideIcon;
    rendererProps: React.ComponentProps<LucideIcon>;
}
export type GetIconTemplateTypeConfig = (input: IconTemplateTypeConfigInput) => IconTemplateTypeConfig;
