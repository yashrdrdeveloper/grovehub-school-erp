import { CONTAINER_GAP_CLASSES, CONTAINER_GRID_BASE_CLASSES, CONTAINER_GRID_COLUMN_CLASSES } from "../../../../../styles/container.layout";
import type { ContainerTemplateProps } from "../../../types/containerTemplate.props";
import type { GetContainerTemplateTypeDefinition } from "./types/containerTemplate.typeDefinition";

export const getContainerGridConfig: GetContainerTemplateTypeDefinition = (props: ContainerTemplateProps) => {
  const { columns = 2, gap = "md" } = props;
  const classNames = [CONTAINER_GRID_BASE_CLASSES, CONTAINER_GRID_COLUMN_CLASSES[columns], CONTAINER_GAP_CLASSES[gap]];

  return {
    renderer: "div",
    classNames,
    rendererProps: {},
  };
};
