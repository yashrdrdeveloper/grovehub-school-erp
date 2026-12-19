import * as React from "react";
import * as AvatarPrimitive from "@radix-ui/react-avatar";
import { cn } from "../../../../helpers/cn";
import { AVATAR_DATA_SLOT } from "../../constants/avatar.dataSlots";
import { AVATAR_IMAGE_CLASSES } from "./styles/avatarImage.classes";
import type { AvatarImageProps } from "./types/avatarImage.props";

export const AvatarImage = (props: AvatarImageProps): React.JSX.Element => {
  const { className, ...rest } = props;
  const imageClassName = cn(AVATAR_IMAGE_CLASSES, className);

  return <AvatarPrimitive.Image className={imageClassName} data-slot={AVATAR_DATA_SLOT.IMAGE} {...rest} />;
};
