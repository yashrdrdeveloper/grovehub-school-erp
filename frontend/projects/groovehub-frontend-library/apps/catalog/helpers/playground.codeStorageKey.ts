import { PLAYGROUND_CODE_STORAGE_PREFIX } from "../constants/playground";

export const getPlaygroundCodeStorageKey = (entryId: string): string => `${PLAYGROUND_CODE_STORAGE_PREFIX}${entryId}`;
