import { setLibraryProviderInitialized } from "./libraryProvider.initialization";
export const installLibraryProviderGlobals = (api) => {
    const currentGlobals = globalThis;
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
        const target = globalThis;
        const globalKeys = Object.keys(previousApi);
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
