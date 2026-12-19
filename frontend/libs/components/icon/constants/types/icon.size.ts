import type { ICON_SIZE } from "../icon.size";

export type IconSize = (typeof ICON_SIZE)[keyof typeof ICON_SIZE];
