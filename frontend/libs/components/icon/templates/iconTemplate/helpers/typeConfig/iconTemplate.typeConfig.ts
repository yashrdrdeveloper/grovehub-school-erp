import { ICON_TEMPLATE_TYPE_CONFIG } from "./config/iconTemplate.typeConfig";
import type { GetIconTemplateTypeConfig } from "./config/types/iconTemplate.typeConfig";

export const getIconTemplateTypeConfig: GetIconTemplateTypeConfig = (input) => {
  const { iconType } = input;
  const iconTypeConfig = ICON_TEMPLATE_TYPE_CONFIG[iconType];

  return iconTypeConfig(input);
};
