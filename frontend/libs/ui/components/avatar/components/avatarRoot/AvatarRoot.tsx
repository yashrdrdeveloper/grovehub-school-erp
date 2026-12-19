import * as React from "react";
import * as AvatarPrimitive from "@radix-ui/react-avatar";
import { cn } from "../../../../helpers/cn";
import { AVATAR_DATA_SLOT } from "../../constants/avatar.dataSlots";
import { AVATAR_SIZE } from "../../constants/avatar.size";
import { AVATAR_ROOT_CLASSES } from "./styles/avatarRoot.classes";
import type { AvatarRootProps } from "./types/avatarRoot.props";

export const AvatarRoot = (props: AvatarRootProps): React.JSX.Element => {
  const { className, size = AVATAR_SIZE.MEDIUM, ...rest } = props;
  const rootClassName = cn(AVATAR_ROOT_CLASSES, className);

  return (
    <AvatarPrimitive.Root
      className={rootClassName}
      data-size={size}
      data-slot={AVATAR_DATA_SLOT.ROOT}
      {...rest}
    />
  );
};
