import { CONTAINER_SECTION_CLASSES } from "../../../../../styles/container.layout";
const getSectionRendererProps = (label) => {
    if (label !== undefined) {
        return { "aria-label": label };
    }
    else {
        return {};
    }
};
export const getContainerSectionConfig = (props) => {
    const { label } = props;
    const classNames = [CONTAINER_SECTION_CLASSES];
    const rendererProps = getSectionRendererProps(label);
    return {
        renderer: "section",
        classNames,
        rendererProps,
    };
};
