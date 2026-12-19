import type { DateInput } from "./getFormattedDate";
export interface FormattedDateAndTimeOptions extends Intl.DateTimeFormatOptions {
    locale?: string;
}
export type GetFormattedDateAndTime = (value: DateInput, options?: FormattedDateAndTimeOptions) => string;
