export interface FormattedRelativeTimeOptions {
    locale?: string;
    now?: Date;
    style?: Intl.RelativeTimeFormatStyle;
}
export type GetFormattedRelativeTime = (value: Date | number, options?: FormattedRelativeTimeOptions) => string;
