import type { LibraryGroup } from "./library.group";

export interface LibraryEntry {
  id: string;
  name: string;
  description: string;
  group: LibraryGroup;
  family: string;
  code: string;
  props: readonly LibraryProp[];
}

export interface LibraryProp {
  name: string;
  type: string;
  defaultValue: string;
  description: string;
  acceptedValues?: readonly string[];
}
