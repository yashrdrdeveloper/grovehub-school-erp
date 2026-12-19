import { CONTAINER_WIDTH } from "../../../constants/container.width";
import type { ContainerWidth } from "../../../constants/types/container.width";

export const CONTAINER_TEMPLATE_DESKTOP_WIDTH_CLASSES: Record<ContainerWidth, string> = {
  [CONTAINER_WIDTH.SMALL]: "max-w-2xl",
  [CONTAINER_WIDTH.MEDIUM]: "max-w-5xl",
  [CONTAINER_WIDTH.LARGE]: "max-w-7xl",
  [CONTAINER_WIDTH.FULL]: "max-w-none",
};
