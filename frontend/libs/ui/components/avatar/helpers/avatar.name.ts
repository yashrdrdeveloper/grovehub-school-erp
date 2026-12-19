import _compact from "lodash/compact";
import _defaultTo from "lodash/defaultTo";
import _head from "lodash/head";
import _isUndefined from "lodash/isUndefined";
import _join from "lodash/join";
import _size from "lodash/size";
import _toArray from "lodash/toArray";
import _toUpper from "lodash/toUpper";
import _trim from "lodash/trim";
import { AVATAR_EMPTY_INITIAL, AVATAR_EMPTY_NAME, AVATAR_FALLBACK_INITIALS, AVATAR_FALLBACK_NAME, AVATAR_NAME_SEPARATOR } from "../constants/avatar.text";
import type { AvatarName } from "../types/avatar.name";
import type { CreateAvatarName, GetAvatarAccessibleName, GetAvatarInitials, GetAvatarName, GetInitialString } from "./types/avatar.name";

const getNameValue: GetInitialString = (name) => {
  const isNameUndefined = _isUndefined(name);

  if (isNameUndefined) {
    return AVATAR_EMPTY_NAME;
  }

  return name;
};

const getInitialString: GetInitialString = (name) => {
  const nameValue = getNameValue(name);
  const trimmedName = _trim(nameValue);
  const nameCharacters = _toArray(trimmedName);
  const firstCharacter = _head(nameCharacters);
  const isFirstCharacterUndefined = _isUndefined(firstCharacter);

  if (isFirstCharacterUndefined) {
    return AVATAR_EMPTY_INITIAL;
  }

  return firstCharacter;
};

export const createAvatarName: CreateAvatarName = (firstName, lastName) => {
  const avatarName: AvatarName = { firstName };
  const isLastNameUndefined = _isUndefined(lastName);

  if (isLastNameUndefined) {
    return avatarName;
  }

  avatarName.lastName = lastName;

  return avatarName;
};

export const getAvatarName: GetAvatarName = (avatarName) => {
  const firstName = _trim(avatarName.firstName);
  const lastName = getNameValue(avatarName.lastName);
  const trimmedLastName = _trim(lastName);
  const nameParts = _compact([firstName, trimmedLastName]);
  const fullName = _join(nameParts, AVATAR_NAME_SEPARATOR);

  return fullName;
};

export const getAvatarInitials: GetAvatarInitials = (avatarName) => {
  const firstInitial = getInitialString(avatarName.firstName);
  const lastInitial = getInitialString(avatarName.lastName);
  const combinedInitials = `${firstInitial}${lastInitial}`;
  const initials = _toUpper(combinedInitials);
  const initialsCount = _size(initials);

  if (initialsCount === 0) {
    return AVATAR_FALLBACK_INITIALS;
  }

  return initials;
};

export const getAvatarAccessibleName: GetAvatarAccessibleName = (alt, name) => {
  const nameCandidates = _compact([alt, name]);
  const firstCandidate = _head(nameCandidates);
  const accessibleName = _defaultTo(firstCandidate, AVATAR_FALLBACK_NAME);

  return accessibleName;
};
