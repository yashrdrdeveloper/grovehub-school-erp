import type { CONTAINER_TYPE } from "../container.type";

export type ContainerType = (typeof CONTAINER_TYPE)[keyof typeof CONTAINER_TYPE];
