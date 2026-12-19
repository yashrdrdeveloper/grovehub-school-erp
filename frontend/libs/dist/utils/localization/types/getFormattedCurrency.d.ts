export interface FormattedCurrencyOptions extends Omit<Intl.NumberFormatOptions, "style" | "currency"> {
    currency: string;
    locale?: string;
}
export type GetFormattedCurrency = (value: number, options: FormattedCurrencyOptions) => string;
