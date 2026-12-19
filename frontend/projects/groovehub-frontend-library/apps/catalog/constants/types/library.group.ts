import type { LIBRARY_GROUP } from "../library.entries";

export type LibraryGroup = (typeof LIBRARY_GROUP)[keyof typeof LIBRARY_GROUP];
