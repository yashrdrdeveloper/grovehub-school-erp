import { DROPDOWN_PRESENTATION } from "../../../../../constants/dropdown.presentation";
import { getDropdownTemplateBottomSheetConfig } from "./dropdownTemplate.bottomSheet";
import { getDropdownTemplateMenuConfig } from "./dropdownTemplate.menu";
const DROPDOWN_TEMPLATE_TYPE_CONFIG = {
    [DROPDOWN_PRESENTATION.BOTTOM_SHEET]: getDropdownTemplateBottomSheetConfig,
    [DROPDOWN_PRESENTATION.MENU]: getDropdownTemplateMenuConfig,
};
export const getDropdownTemplateTypeConfig = (presentation, props) => {
    const getTypeConfig = DROPDOWN_TEMPLATE_TYPE_CONFIG[presentation];
    return getTypeConfig(props);
};
