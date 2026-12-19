import { TEXT_TEMPLATE_TYPE_CONFIG } from "./config/textTemplate.typeConfig";
import type { GetTextTemplateTypeConfig } from "./config/types/textTemplate.typeConfig";

export const getTextTemplateTypeConfig: GetTextTemplateTypeConfig = (as, input) => {
  const getTypeConfig = TEXT_TEMPLATE_TYPE_CONFIG[as];

  return getTypeConfig(input);
};
