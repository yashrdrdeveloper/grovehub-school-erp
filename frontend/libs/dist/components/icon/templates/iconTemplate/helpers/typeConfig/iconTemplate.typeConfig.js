import { ICON_TEMPLATE_TYPE_CONFIG } from "./config/iconTemplate.typeConfig";
export const getIconTemplateTypeConfig = (input) => {
    const { iconType } = input;
    const iconTypeConfig = ICON_TEMPLATE_TYPE_CONFIG[iconType];
    return iconTypeConfig(input);
};
