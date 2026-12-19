import type React from "react";
import { CONTAINER_WIDTH } from "./constants/container.width";
import { ContainerTemplate } from "./templates/containerTemplate";
import type { ContainerProps } from "./types/container.props";

export const Container = (props: ContainerProps): React.JSX.Element => {
  const { width = CONTAINER_WIDTH.FULL, ...rest } = props;

  return <ContainerTemplate {...rest} width={width} />;
};
