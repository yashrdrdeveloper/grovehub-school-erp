import type { AvatarSize } from "../../../../../../constants/types/avatar.size";

export type AvatarTemplateSizeClasses = Record<AvatarSize, string>;

export interface AvatarTemplateDeviceConfig {
  sizeClassNames: AvatarTemplateSizeClasses;
}
