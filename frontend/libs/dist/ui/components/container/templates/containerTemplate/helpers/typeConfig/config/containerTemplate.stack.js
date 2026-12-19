import { CONTAINER_FLEX_ALIGN_CLASSES, CONTAINER_GAP_CLASSES, CONTAINER_STACK_CLASSES } from "../../../../../styles/container.layout";
export const getContainerStackConfig = (props) => {
    const { align = "stretch", gap = "md" } = props;
    const classNames = [CONTAINER_STACK_CLASSES, CONTAINER_FLEX_ALIGN_CLASSES[align], CONTAINER_GAP_CLASSES[gap]];
    return {
        renderer: "div",
        classNames,
        rendererProps: {},
    };
};
