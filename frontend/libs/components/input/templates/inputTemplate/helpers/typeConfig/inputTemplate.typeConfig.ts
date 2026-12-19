import { INPUT_TEMPLATE_TYPE_CONFIG } from "./config/inputTemplate.typeConfig";
import type { GetInputTemplateTypeConfig } from "./types/inputTemplate.typeConfig";

export const getInputTemplateTypeConfig: GetInputTemplateTypeConfig = (type) => {
  return INPUT_TEMPLATE_TYPE_CONFIG[type];
};
