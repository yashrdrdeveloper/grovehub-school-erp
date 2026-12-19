import type { DialogType } from "../../../../../constants/types/dialog.type";
import type { DialogSide } from "../../../../../constants/types/dialog.side";
import type { DialogTemplateDeviceConfig } from "../../deviceConfig/config/types/dialogTemplate.deviceConfig";
import type { DialogTemplateTypeConfig } from "../config/types/dialogTemplate.typeConfig";

export type GetDialogTemplateTypeConfigByType = (
  type: DialogType,
  deviceConfig: DialogTemplateDeviceConfig,
  side: DialogSide,
) => DialogTemplateTypeConfig;
