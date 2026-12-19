import type React from "react";
import type { DropdownPresentation } from "../../../../../../constants/types/dropdown.presentation";
import type { DropdownTemplateProps } from "../../../../types/dropdownTemplate.props";
export interface DropdownTemplateTypeConfig {
    renderer: React.ComponentType<DropdownTemplateProps>;
    rendererProps: DropdownTemplateProps;
}
export type GetDropdownTemplateTypeConfig = (props: DropdownTemplateProps) => DropdownTemplateTypeConfig;
export type ResolveDropdownTemplateTypeConfig = (presentation: DropdownPresentation, props: DropdownTemplateProps) => DropdownTemplateTypeConfig;
