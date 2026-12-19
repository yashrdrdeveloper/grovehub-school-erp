import { useEffect, useMemo, useSyncExternalStore } from "react";
import { useInternationalization } from "../../../localizationProvider/hooks/useInternationalization/useInternationalization";
import { createLibraryProviderGlobalApi } from "../../helpers/libraryProvider.createGlobalApi";
import { installLibraryProviderGlobals } from "../../helpers/libraryProvider.installGlobals";
import { getLibraryProviderInitializedSnapshot, subscribeToLibraryProviderInitialization } from "../../helpers/libraryProvider.initialization";
import type { UseLibraryProviderInitialization } from "./types/useLibraryProviderInitialization";

export const useLibraryProviderInitialization: UseLibraryProviderInitialization = () => {
  const localization = useInternationalization();
  const initialized = useSyncExternalStore(
    subscribeToLibraryProviderInitialization,
    getLibraryProviderInitializedSnapshot,
    () => false,
  );
  const globalApi = useMemo(() => createLibraryProviderGlobalApi(localization), [localization]);

  useEffect(() => installLibraryProviderGlobals(globalApi), [globalApi]);
  return initialized;
};
