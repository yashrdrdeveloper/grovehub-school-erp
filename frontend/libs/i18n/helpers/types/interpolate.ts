import type { TranslationValue, TranslationValues } from "../../types/translate";

export type Interpolate = (message: string, values?: TranslationValue | TranslationValues) => string;
