export interface FormattedNumberOptions extends Intl.NumberFormatOptions {
    locale?: string;
}
export type GetFormattedNumber = (value: number, options?: FormattedNumberOptions) => string;
