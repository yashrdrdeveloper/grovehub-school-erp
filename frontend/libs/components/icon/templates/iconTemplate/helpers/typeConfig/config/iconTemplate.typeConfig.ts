import { ICON_TYPE } from "../../../../../constants/icon.type";
import type { IconType } from "../../../../../constants/types/icon.type";
import { getIconFilledConfig } from "./icon.filled";
import { getIconOutlineConfig } from "./icon.outline";
import type { GetIconTemplateTypeConfig } from "./types/iconTemplate.typeConfig";

export const ICON_TEMPLATE_TYPE_CONFIG: Record<IconType, GetIconTemplateTypeConfig> = {
  [ICON_TYPE.OUTLINE]: getIconOutlineConfig,
  [ICON_TYPE.FILLED]: getIconFilledConfig,
};
