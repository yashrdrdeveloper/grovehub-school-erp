import * as React from "react";
import * as AvatarPrimitive from "@radix-ui/react-avatar";
import { cn } from "../../../../helpers/cn";
import { AVATAR_DATA_SLOT } from "../../constants/avatar.dataSlots";
import { AVATAR_FALLBACK_CLASSES } from "./styles/avatarFallback.classes";
import type { AvatarFallbackProps } from "./types/avatarFallback.props";

export const AvatarFallback = (props: AvatarFallbackProps): React.JSX.Element => {
  const { className, ...rest } = props;
  const fallbackClassName = cn(AVATAR_FALLBACK_CLASSES, className);

  return <AvatarPrimitive.Fallback className={fallbackClassName} data-slot={AVATAR_DATA_SLOT.FALLBACK} {...rest} />;
};
