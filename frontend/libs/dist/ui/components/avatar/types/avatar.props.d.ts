import type React from "react";
import type { AvatarSize } from "../constants/types/avatar.size";
import type { AvatarName } from "./avatar.name";
export interface AvatarProps extends AvatarName {
    src?: string;
    alt?: string;
    size?: AvatarSize;
    className?: string;
    imageProps?: Omit<React.ImgHTMLAttributes<HTMLImageElement>, "src" | "alt">;
}
