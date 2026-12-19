import type React from "react";
import type { TextAs } from "../../../../../../constants/types/text.as";
import type { TextSize } from "../../../../../../constants/types/text.size";
import type { TextTemplateDeviceConfig } from "../../../deviceConfig/config/types/textTemplate.deviceConfig";
import type { TextElementProps } from "../../../../../../types/text.props";
export interface TextTemplateTypeConfigInput {
    className: string | undefined;
    deviceConfig: TextTemplateDeviceConfig;
    restProps: TextElementProps;
    size: TextSize;
}
export interface TextTemplateTypeConfig {
    renderer: React.ElementType;
    rendererProps: TextElementProps;
}
export type GetTextElementConfig = (input: TextTemplateTypeConfigInput) => TextTemplateTypeConfig;
export type GetTextTemplateTypeConfig = (as: TextAs, input: TextTemplateTypeConfigInput) => TextTemplateTypeConfig;
