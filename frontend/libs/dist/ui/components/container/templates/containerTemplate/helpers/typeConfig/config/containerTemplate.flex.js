import _concat from "lodash/concat";
import { CONTAINER_FLEX_ALIGN_CLASSES, CONTAINER_FLEX_BASE_CLASSES, CONTAINER_FLEX_DIRECTION_CLASSES, CONTAINER_FLEX_JUSTIFY_CLASSES, CONTAINER_FLEX_WRAP_CLASSES, CONTAINER_GAP_CLASSES, } from "../../../../../styles/container.layout";
const getFlexWrapClassNames = (wrap) => {
    if (wrap === true) {
        return [CONTAINER_FLEX_WRAP_CLASSES];
    }
    else {
        return [];
    }
};
export const getContainerFlexConfig = (props) => {
    const { align = "stretch", direction = "row", gap = "none", justify = "start", wrap } = props;
    const baseClassNames = [
        CONTAINER_FLEX_BASE_CLASSES,
        CONTAINER_FLEX_DIRECTION_CLASSES[direction],
        CONTAINER_FLEX_ALIGN_CLASSES[align],
        CONTAINER_FLEX_JUSTIFY_CLASSES[justify],
        CONTAINER_GAP_CLASSES[gap],
    ];
    const classNames = _concat(baseClassNames, getFlexWrapClassNames(wrap));
    return {
        renderer: "div",
        classNames,
        rendererProps: {},
    };
};
