export const createLibraryProviderGlobalApi = (localization) => ({
    __: localization.__,
    getFormattedNumber: localization.getFormattedNumber,
    getFormattedCurrency: localization.getFormattedCurrency,
    getFormattedDate: localization.getFormattedDate,
    getFormattedTime: localization.getFormattedTime,
    getFormattedDateAndTime: localization.getFormattedDateAndTime,
    getFormattedRelativeTime: localization.getFormattedRelativeTime,
});
