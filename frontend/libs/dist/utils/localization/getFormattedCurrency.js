export const getFormattedCurrency = (value, options) => {
    if (!Number.isFinite(value))
        throw new RangeError("Currency amount must be finite");
    const { currency, locale = "en", ...formatOptions } = options;
    return new Intl.NumberFormat(locale, { ...formatOptions, currency, style: "currency" }).format(value);
};
