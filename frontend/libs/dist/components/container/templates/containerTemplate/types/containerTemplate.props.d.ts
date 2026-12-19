import type { ContainerProps } from "../../../types/container.props";
export interface ContainerTemplateProps extends ContainerProps {
    width: NonNullable<ContainerProps["width"]>;
}
