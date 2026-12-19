import _includes from "lodash/includes";
import _size from "lodash/size";
import _toLower from "lodash/toLower";
import type { LibraryEntry } from "../../../constants/types/library.entry";

export const matchesLibraryEntry = (entry: LibraryEntry, searchNeedle: string): boolean => {
  const searchable = _toLower(`${entry.name} ${entry.description} ${entry.group}`);
  return _size(searchNeedle) === 0 || _includes(searchable, searchNeedle);
};
