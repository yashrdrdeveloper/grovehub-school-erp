import { CONTAINER_WIDTH } from "../../../constants/container.width";
import type { ContainerWidth } from "../../../constants/types/container.width";

export const CONTAINER_TEMPLATE_MOBILE_WIDTH_CLASSES: Record<ContainerWidth, string> = {
  [CONTAINER_WIDTH.SMALL]: "max-w-none",
  [CONTAINER_WIDTH.MEDIUM]: "max-w-none",
  [CONTAINER_WIDTH.LARGE]: "max-w-none",
  [CONTAINER_WIDTH.FULL]: "max-w-none",
};
