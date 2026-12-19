import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import type { DialogSide } from "../../../../constants/types/dialog.side";
import type { DialogType } from "../../../../constants/types/dialog.type";
import type { DialogTemplateTypeConfig } from "../typeConfig/config/types/dialogTemplate.typeConfig";

export type GetDialogTemplateLayoutConfig = (
  breakpoint: BreakpointType,
  type: DialogType,
  side: DialogSide,
) => DialogTemplateTypeConfig;
