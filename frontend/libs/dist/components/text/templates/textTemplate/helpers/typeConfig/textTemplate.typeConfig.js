import { TEXT_TEMPLATE_TYPE_CONFIG } from "./config/textTemplate.typeConfig";
export const getTextTemplateTypeConfig = (as, input) => {
    const getTypeConfig = TEXT_TEMPLATE_TYPE_CONFIG[as];
    return getTypeConfig(input);
};
