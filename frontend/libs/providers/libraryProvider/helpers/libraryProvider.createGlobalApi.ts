import type { InternationalizationFacade } from "../../localizationProvider/hooks/useInternationalization/types/useInternationalization.facade";
import type { LibraryProviderGlobalApi } from "../types/libraryProvider.globals";
import type { CreateLibraryProviderGlobalApi } from "./types/libraryProvider.createGlobalApi";

export const createLibraryProviderGlobalApi: CreateLibraryProviderGlobalApi = (
  localization: InternationalizationFacade,
): LibraryProviderGlobalApi => ({
  __: localization.__,
  getFormattedNumber: localization.getFormattedNumber,
  getFormattedCurrency: localization.getFormattedCurrency,
  getFormattedDate: localization.getFormattedDate,
  getFormattedTime: localization.getFormattedTime,
  getFormattedDateAndTime: localization.getFormattedDateAndTime,
  getFormattedRelativeTime: localization.getFormattedRelativeTime,
});
