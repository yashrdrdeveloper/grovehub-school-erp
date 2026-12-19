import type React from "react";
import type { AvatarSize } from "../../../constants/types/avatar.size";
export interface AvatarTemplateProps {
    children: React.ReactNode;
    className?: string;
    size: AvatarSize;
}
