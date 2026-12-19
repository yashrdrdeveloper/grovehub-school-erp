import type { ICON_TYPE } from "../icon.type";

export type IconType = (typeof ICON_TYPE)[keyof typeof ICON_TYPE];
