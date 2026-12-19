import type React from "react";
import type { InputTemplateDeviceConfig } from "../deviceConfig/config/types/inputTemplate.deviceConfig";
import type { InputProps } from "../../../../types/input.props";
import type { InputRendererProps } from "../../types/inputRenderer.props";

export interface GetInputTemplateRendererPropsInput {
  deviceConfig: InputTemplateDeviceConfig;
  inputProps: InputProps;
  inputRef: React.ForwardedRef<HTMLInputElement>;
}

export type GetInputTemplateRendererProps = (
  input: GetInputTemplateRendererPropsInput,
) => InputRendererProps;
