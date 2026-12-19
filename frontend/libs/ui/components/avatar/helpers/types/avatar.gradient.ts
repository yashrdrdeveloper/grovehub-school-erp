import type { AvatarGradient } from "../../constants/types/avatar.gradient";
import type { AvatarName } from "../../types/avatar.name";

export type GetAvatarGradient = (avatarName: AvatarName) => AvatarGradient;

export type GetAvatarGradientHashReducer = (hash: number, character: string) => number;
