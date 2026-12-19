import type React from "react";
import type { AvatarSize } from "../../../constants/types/avatar.size";
export interface AvatarRootProps extends React.ComponentProps<"span"> {
    size?: AvatarSize;
}
