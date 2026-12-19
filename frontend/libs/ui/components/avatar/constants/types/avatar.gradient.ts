import type { AVATAR_GRADIENT } from "../avatar.gradient";

export type AvatarGradient = (typeof AVATAR_GRADIENT)[keyof typeof AVATAR_GRADIENT];
