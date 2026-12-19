import type React from "react";
import type { ContainerTemplateProps } from "../../../../types/containerTemplate.props";
export interface ContainerTemplateTypeDefinition {
    renderer: React.ElementType;
    classNames: string[];
    rendererProps: React.HTMLAttributes<HTMLElement>;
}
export type GetContainerTemplateTypeDefinition = (props: ContainerTemplateProps) => ContainerTemplateTypeDefinition;
