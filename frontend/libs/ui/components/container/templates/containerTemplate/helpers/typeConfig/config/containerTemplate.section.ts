import type React from "react";
import { CONTAINER_SECTION_CLASSES } from "../../../../../styles/container.layout";
import type { ContainerTemplateProps } from "../../../types/containerTemplate.props";
import type { GetContainerTemplateTypeDefinition } from "./types/containerTemplate.typeDefinition";

const getSectionRendererProps = (label: string | undefined): React.HTMLAttributes<HTMLElement> => {
  if (label !== undefined) {
    return { "aria-label": label };
  } else {
    return {};
  }
};

export const getContainerSectionConfig: GetContainerTemplateTypeDefinition = (props: ContainerTemplateProps) => {
  const { label } = props;
  const classNames = [CONTAINER_SECTION_CLASSES];
  const rendererProps = getSectionRendererProps(label);

  return {
    renderer: "section",
    classNames,
    rendererProps,
  };
};
