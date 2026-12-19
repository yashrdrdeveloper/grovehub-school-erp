import type { InternationalizationFacade } from "../../../localizationProvider/hooks/useInternationalization/types/useInternationalization.facade";
import type { LibraryProviderGlobalApi } from "../../types/libraryProvider.globals";

export type CreateLibraryProviderGlobalApi = (localization: InternationalizationFacade) => LibraryProviderGlobalApi;
