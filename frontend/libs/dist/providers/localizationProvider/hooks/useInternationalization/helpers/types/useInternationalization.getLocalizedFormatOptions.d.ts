export type GetInternationalizationFormatOptions = <Options extends {
    locale?: string | undefined;
    timeZone?: string | undefined;
}>(options: Options, locale: string, fallbackTimeZone?: string) => Options & {
    locale: string;
    timeZone?: string | undefined;
};
