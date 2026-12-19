import { jsx as _jsx } from "react/jsx-runtime";
import { CONTAINER_WIDTH } from "./constants/container.width";
import { ContainerTemplate } from "./templates/containerTemplate/ContainerTemplate";
export const Container = (props) => {
    const { width = CONTAINER_WIDTH.FULL, ...rest } = props;
    return _jsx(ContainerTemplate, { ...rest, width: width });
};
