import { ICON_TYPE } from "../../../../../constants/icon.type";
import { getIconFilledConfig } from "./icon.filled";
import { getIconOutlineConfig } from "./icon.outline";
export const ICON_TEMPLATE_TYPE_CONFIG = {
    [ICON_TYPE.OUTLINE]: getIconOutlineConfig,
    [ICON_TYPE.FILLED]: getIconFilledConfig,
};
