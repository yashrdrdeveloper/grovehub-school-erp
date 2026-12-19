import { interpolate } from "./interpolate";
import type { CreateTranslator } from "./types/createTranslator";
import type { Translate, TranslationCatalog, TranslationValues, TranslationValue } from "../types/translate";

export const createTranslator: CreateTranslator = (catalog: TranslationCatalog): Translate => {
  return (message: string, values?: TranslationValue | TranslationValues): string => {
    return interpolate(catalog[message] ?? message, values);
  };
};
