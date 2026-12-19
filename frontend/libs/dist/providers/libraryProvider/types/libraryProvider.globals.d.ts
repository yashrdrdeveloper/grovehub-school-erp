import type { InternationalizationFacade } from "../../localizationProvider/hooks/useInternationalization/types/useInternationalization.facade";
export type LibraryProviderGlobalApi = Omit<InternationalizationFacade, "locale">;
declare global {
    var __: LibraryProviderGlobalApi["__"];
    var getFormattedNumber: LibraryProviderGlobalApi["getFormattedNumber"];
    var getFormattedCurrency: LibraryProviderGlobalApi["getFormattedCurrency"];
    var getFormattedDate: LibraryProviderGlobalApi["getFormattedDate"];
    var getFormattedTime: LibraryProviderGlobalApi["getFormattedTime"];
    var getFormattedDateAndTime: LibraryProviderGlobalApi["getFormattedDateAndTime"];
    var getFormattedRelativeTime: LibraryProviderGlobalApi["getFormattedRelativeTime"];
}
