export const getInternationalizationFormatOptions = (options, locale, fallbackTimeZone) => {
    const timeZone = options.timeZone ?? fallbackTimeZone;
    return {
        ...options,
        locale,
        ...(timeZone === undefined ? {} : { timeZone }),
    };
};
