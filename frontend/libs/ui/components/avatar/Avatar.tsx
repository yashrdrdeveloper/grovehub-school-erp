import type React from "react";
import { cn } from "../../helpers/cn";

import { AvatarFallback } from "./components/avatarFallback/AvatarFallback";
import { AvatarImage } from "./components/avatarImage/AvatarImage";
import { AVATAR_SIZE } from "./constants/avatar.size";
import { AVATAR_FALLBACK_ROLE } from "./constants/avatar.role";
import { AVATAR_GRADIENT_CLASSES, AVATAR_INITIALS_CLASSES } from "./styles/avatar.styles";
import { createAvatarName, getAvatarAccessibleName, getAvatarInitials, getAvatarName } from "./helpers/avatar.name";
import { getAvatarGradient } from "./helpers/avatar.gradient";
import { AvatarTemplate } from "./templates/avatarTemplate/AvatarTemplate";
import type { AvatarProps } from "./types/avatar.props";

export const Avatar = (props: AvatarProps): React.JSX.Element => {
  const { alt, firstName, imageProps, lastName, size = AVATAR_SIZE.MEDIUM, src, ...rest } = props;
  const avatarNameInput = createAvatarName(firstName, lastName);
  const name = getAvatarName(avatarNameInput);
  const accessibleName = getAvatarAccessibleName(alt, name);
  const initials = getAvatarInitials(avatarNameInput);
  const gradient = getAvatarGradient(avatarNameInput);
  const fallbackClassName = cn(AVATAR_INITIALS_CLASSES, AVATAR_GRADIENT_CLASSES[gradient]);

  return (
    <AvatarTemplate {...rest} size={size}>
      <AvatarImage alt={accessibleName} src={src} {...imageProps} />
      <AvatarFallback aria-label={accessibleName} className={fallbackClassName} role={AVATAR_FALLBACK_ROLE}>
        {initials}
      </AvatarFallback>
    </AvatarTemplate>
  );
};
