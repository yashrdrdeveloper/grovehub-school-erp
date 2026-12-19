import _has from "lodash/has";
import _isUndefined from "lodash/isUndefined";
import _partial from "lodash/partial";
import _some from "lodash/some";
import { toDate } from "./helpers/toDate";
const DATE_COMPONENT_OPTIONS = [
    "weekday",
    "era",
    "year",
    "month",
    "day",
    "hour",
    "minute",
    "second",
    "fractionalSecondDigits",
    "dayPeriod",
    "timeZoneName",
];
export const getFormattedDate = (value, options = {}) => {
    const date = toDate(value);
    if (!Number.isFinite(date.getTime()))
        throw new RangeError("Date value is invalid");
    const { locale = "en", ...formatOptions } = options;
    const dateOptions = typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/u.test(value) ? { timeZone: "UTC", ...formatOptions } : formatOptions;
    const formatterOptions = getFormatterOptions(dateOptions);
    return new Intl.DateTimeFormat(locale, formatterOptions).format(date);
};
const getFormatterOptions = (options) => {
    const hasDateComponent = _some(DATE_COMPONENT_OPTIONS, _partial(_has, options));
    const hasDateStyle = !_isUndefined(options.dateStyle);
    if (hasDateComponent || hasDateStyle) {
        return options;
    }
    return { dateStyle: "medium", ...options };
};
