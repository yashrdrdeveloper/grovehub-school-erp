import { toDate } from "./helpers/toDate";
export const getFormattedDateAndTime = (value, options = {}) => {
    const date = toDate(value);
    if (!Number.isFinite(date.getTime()))
        throw new RangeError("Date value is invalid");
    const { locale = "en", ...formatOptions } = options;
    return new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short", ...formatOptions }).format(date);
};
