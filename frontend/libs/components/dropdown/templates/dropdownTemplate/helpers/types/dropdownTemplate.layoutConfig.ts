import type { BreakpointType } from "../../../../../../hooks/useBreakpoint";
import type { DropdownTemplateProps } from "../../types/dropdownTemplate.props";
import type { DropdownTemplateTypeConfig } from "../typeConfig/config/types/dropdownTemplate.typeConfig";

export type GetDropdownTemplateLayoutConfig = (breakpoint: BreakpointType, props: DropdownTemplateProps) => DropdownTemplateTypeConfig;
