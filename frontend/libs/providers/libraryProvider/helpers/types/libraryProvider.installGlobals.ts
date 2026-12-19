import type { LibraryProviderGlobalApi } from "../../types/libraryProvider.globals";

export type InstallLibraryProviderGlobals = (api: LibraryProviderGlobalApi) => () => void;
