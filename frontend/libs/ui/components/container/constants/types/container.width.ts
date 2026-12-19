import type { CONTAINER_WIDTH } from "../container.width";

export type ContainerWidth = (typeof CONTAINER_WIDTH)[keyof typeof CONTAINER_WIDTH];
