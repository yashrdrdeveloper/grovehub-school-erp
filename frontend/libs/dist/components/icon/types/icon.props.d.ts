import type React from "react";
import type { LucideIcon } from "lucide-react";
import type { IconSize } from "../constants/types/icon.size";
import type { IconType } from "../constants/types/icon.type";
export interface IconProps extends Omit<React.ComponentProps<LucideIcon>, "aria-hidden" | "aria-label" | "fill" | "size" | "strokeWidth"> {
    icon: LucideIcon;
    iconType?: IconType;
    size?: IconSize;
    label?: string;
}
