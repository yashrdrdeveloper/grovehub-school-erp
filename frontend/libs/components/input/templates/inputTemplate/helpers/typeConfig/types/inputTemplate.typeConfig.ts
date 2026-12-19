import type React from "react";
import type { InputType } from "../../../../../constants/types/input.type";
import type { InputRendererProps } from "../../../types/inputRenderer.props";

export type InputRenderer = React.ComponentType<InputRendererProps>;

export interface InputTemplateTypeConfig {
  renderer: InputRenderer;
}

export type GetInputTemplateTypeConfig = (type: InputType) => InputTemplateTypeConfig;
