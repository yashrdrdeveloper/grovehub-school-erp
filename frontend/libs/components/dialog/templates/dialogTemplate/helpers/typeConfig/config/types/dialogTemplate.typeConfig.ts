import type { DialogSide } from "../../../../../../constants/types/dialog.side";
import type { DialogTemplateDeviceConfig } from "../../../deviceConfig/config/types/dialogTemplate.deviceConfig";

export interface DialogTemplateTypeConfig {
  className: string;
}

export type GetDialogTemplateTypeConfig = (
  deviceConfig: DialogTemplateDeviceConfig,
  side: DialogSide,
) => DialogTemplateTypeConfig;
