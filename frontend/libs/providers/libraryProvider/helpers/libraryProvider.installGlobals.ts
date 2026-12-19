import type { InstallLibraryProviderGlobals } from "./types/libraryProvider.installGlobals";
import type { LibraryProviderGlobalApi } from "../types/libraryProvider.globals";
import { setLibraryProviderInitialized } from "./libraryProvider.initialization";

export const installLibraryProviderGlobals: InstallLibraryProviderGlobals = (api) => {
  const currentGlobals = globalThis as unknown as Partial<LibraryProviderGlobalApi>;
  const previousApi = {
    __: currentGlobals.__,
    getFormattedNumber: currentGlobals.getFormattedNumber,
    getFormattedCurrency: currentGlobals.getFormattedCurrency,
    getFormattedDate: currentGlobals.getFormattedDate,
    getFormattedTime: currentGlobals.getFormattedTime,
    getFormattedDateAndTime: currentGlobals.getFormattedDateAndTime,
    getFormattedRelativeTime: currentGlobals.getFormattedRelativeTime,
  };
  Object.assign(globalThis, api);
  setLibraryProviderInitialized(true);

  return () => {
    const target = globalThis as unknown as Record<keyof LibraryProviderGlobalApi, unknown>;
    const globalKeys = Object.keys(previousApi) as (keyof LibraryProviderGlobalApi)[];
    for (const key of globalKeys) {
      const previousValue = previousApi[key];
      if (previousValue === undefined) {
        Reflect.deleteProperty(globalThis, key);
        continue;
      }
      target[key] = previousValue;
    }
    setLibraryProviderInitialized(false);
  };
};
