import type { AvatarName } from "../../types/avatar.name";

export type CreateAvatarName = (firstName: string, lastName?: string) => AvatarName;

export type GetAvatarName = (avatarName: AvatarName) => string;

export type GetAvatarInitials = (avatarName: AvatarName) => string;

export type GetAvatarAccessibleName = (alt: string | undefined, name: string) => string;

export type GetInitialString = (name: string | undefined) => string;
