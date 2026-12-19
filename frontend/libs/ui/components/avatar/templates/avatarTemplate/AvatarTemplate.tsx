import type React from "react";
import { useBreakpoint } from "../../../../../hooks/useBreakpoint/useBreakpoint";
import { cn } from "../../../../helpers/cn";
import { AvatarRoot } from "../../components/avatarRoot/AvatarRoot";
import { getAvatarTemplateDeviceConfig } from "./helpers/deviceConfig/avatarTemplate.deviceConfig";
import type { AvatarTemplateProps } from "./types/avatarTemplate.props";

export const AvatarTemplate: React.FC<AvatarTemplateProps> = (props) => {
  const { children, className, size } = props;
  const breakpoint = useBreakpoint();
  const deviceConfig = getAvatarTemplateDeviceConfig(breakpoint);
  const sizeClassName = deviceConfig.sizeClassNames[size];
  const resolvedClassName = cn(sizeClassName, className);

  return (
    <AvatarRoot className={resolvedClassName} size={size}>
      {children}
    </AvatarRoot>
  );
};
