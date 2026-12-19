import { DROPDOWN_PRESENTATION } from "../../../../../constants/dropdown.presentation";
import type { DropdownPresentation } from "../../../../../constants/types/dropdown.presentation";
import { getDropdownTemplateBottomSheetConfig } from "./dropdownTemplate.bottomSheet";
import { getDropdownTemplateMenuConfig } from "./dropdownTemplate.menu";
import type { GetDropdownTemplateTypeConfig, ResolveDropdownTemplateTypeConfig } from "./types/dropdownTemplate.typeConfig";

const DROPDOWN_TEMPLATE_TYPE_CONFIG: Record<DropdownPresentation, GetDropdownTemplateTypeConfig> = {
  [DROPDOWN_PRESENTATION.BOTTOM_SHEET]: getDropdownTemplateBottomSheetConfig,
  [DROPDOWN_PRESENTATION.MENU]: getDropdownTemplateMenuConfig,
};

export const getDropdownTemplateTypeConfig: ResolveDropdownTemplateTypeConfig = (presentation, props) => {
  const getTypeConfig = DROPDOWN_TEMPLATE_TYPE_CONFIG[presentation];

  return getTypeConfig(props);
};
