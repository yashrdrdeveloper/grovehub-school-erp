import _reduce from "lodash/reduce";
import _isUndefined from "lodash/isUndefined";
import _size from "lodash/size";
import _toArray from "lodash/toArray";
import _toLower from "lodash/toLower";
import { AVATAR_GRADIENT, AVATAR_GRADIENT_ORDER } from "../constants/avatar.gradient";
import { AVATAR_HASH_MULTIPLIER, AVATAR_HASH_SEED } from "../constants/avatar.hash";
import type { GetAvatarGradient, GetAvatarGradientHashReducer } from "./types/avatar.gradient";
import { getAvatarName } from "./avatar.name";

const getNextAvatarHash: GetAvatarGradientHashReducer = (hash, character) => {
  const characterCode = character.codePointAt(0);
  const normalizedCharacterCode = characterCode ?? AVATAR_HASH_SEED;
  const multipliedHash = hash * AVATAR_HASH_MULTIPLIER;
  const addedHash = multipliedHash + normalizedCharacterCode;
  const normalizedHash = addedHash >>> 0;

  return normalizedHash;
};

export const getAvatarGradient: GetAvatarGradient = (avatarName) => {
  const name = getAvatarName(avatarName);
  const normalizedName = _toLower(name);
  const nameCharacters = _toArray(normalizedName);
  const hash = _reduce(nameCharacters, getNextAvatarHash, AVATAR_HASH_SEED);
  const gradientCount = _size(AVATAR_GRADIENT_ORDER);
  const gradientIndex = hash % gradientCount;
  const gradient = AVATAR_GRADIENT_ORDER[gradientIndex];
  const isGradientUndefined = _isUndefined(gradient);

  if (isGradientUndefined) {
    return AVATAR_GRADIENT.INDIGO_FUCHSIA;
  }

  return gradient;
};
