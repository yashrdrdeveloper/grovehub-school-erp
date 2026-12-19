export const getFormattedNumber = (value, options = {}) => {
    if (!Number.isFinite(value))
        throw new RangeError("Number must be finite");
    const { locale = "en", ...formatOptions } = options;
    return new Intl.NumberFormat(locale, formatOptions).format(value);
};
