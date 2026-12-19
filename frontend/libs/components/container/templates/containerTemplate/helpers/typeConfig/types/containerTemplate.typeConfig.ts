import type React from "react";
import type { ContainerTemplateProps } from "../../../types/containerTemplate.props";

export interface ContainerTemplateTypeDefinition {
  renderer: React.ElementType;
  getClassNames: (props: ContainerTemplateProps) => string[];
}

export interface ContainerTemplateTypeConfig {
  renderer: React.ElementType;
  rendererProps: React.HTMLAttributes<HTMLElement>;
}

export type GetContainerTemplateTypeConfig = (
  props: ContainerTemplateProps,
  baseClassNames: string[],
) => ContainerTemplateTypeConfig;
