import { CONTAINER_GAP_CLASSES, CONTAINER_GRID_BASE_CLASSES, CONTAINER_GRID_COLUMN_CLASSES } from "../../../../../styles/container.layout";
export const getContainerGridConfig = (props) => {
    const { columns = 2, gap = "md" } = props;
    const classNames = [CONTAINER_GRID_BASE_CLASSES, CONTAINER_GRID_COLUMN_CLASSES[columns], CONTAINER_GAP_CLASSES[gap]];
    return {
        renderer: "div",
        classNames,
        rendererProps: {},
    };
};
