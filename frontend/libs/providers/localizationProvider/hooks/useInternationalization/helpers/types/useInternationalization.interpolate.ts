import type { TranslationValue, TranslationValues } from "../../types/translate";

export type UseInternationalizationInterpolate = (message: string, values?: TranslationValue | TranslationValues) => string;
