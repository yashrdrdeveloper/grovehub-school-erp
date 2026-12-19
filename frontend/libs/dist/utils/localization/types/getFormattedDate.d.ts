export type DateInput = Date | number | string;
export interface FormattedDateOptions extends Omit<Intl.DateTimeFormatOptions, "timeStyle"> {
    locale?: string;
    timeZone?: string;
}
export type GetFormattedDate = (value: DateInput, options?: FormattedDateOptions) => string;
