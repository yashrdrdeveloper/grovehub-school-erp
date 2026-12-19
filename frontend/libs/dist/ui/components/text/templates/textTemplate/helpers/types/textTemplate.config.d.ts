import type { BreakpointType } from "../../../../../../../hooks/constants/types/breakpoint.type";
import type { TextTemplateConfig } from "../config/types/textTemplate.config";
export type GetTextTemplateConfig = (breakpoint: BreakpointType) => TextTemplateConfig;
