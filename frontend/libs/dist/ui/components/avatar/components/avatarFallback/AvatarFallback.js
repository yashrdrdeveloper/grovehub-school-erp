import { jsx as _jsx } from "react/jsx-runtime";
import * as React from "react";
import * as AvatarPrimitive from "@radix-ui/react-avatar";
import { cn } from "../../../../helpers/cn";
import { AVATAR_DATA_SLOT } from "../../constants/avatar.dataSlots";
import { AVATAR_FALLBACK_CLASSES } from "./styles/avatarFallback.classes";
export const AvatarFallback = (props) => {
    const { className, ...rest } = props;
    const fallbackClassName = cn(AVATAR_FALLBACK_CLASSES, className);
    return _jsx(AvatarPrimitive.Fallback, { className: fallbackClassName, "data-slot": AVATAR_DATA_SLOT.FALLBACK, ...rest });
};
