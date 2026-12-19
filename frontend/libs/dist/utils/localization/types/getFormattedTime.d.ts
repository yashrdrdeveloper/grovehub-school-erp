import type { DateInput } from "./getFormattedDate";
export interface FormattedTimeOptions extends Pick<Intl.DateTimeFormatOptions, "hour" | "minute" | "second" | "hour12" | "timeZone"> {
    locale?: string;
}
export type GetFormattedTime = (value: DateInput, options?: FormattedTimeOptions) => string;
