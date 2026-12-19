export type TranslationValue = string | number | boolean;
export type TranslationValues = Readonly<Record<string, TranslationValue>>;

export interface Translate {
  (message: string, values?: TranslationValue | TranslationValues): string;
}

export type SetActiveTranslator = (translate: Translate) => void;

export type TranslationCatalog = Readonly<Record<string, string>>;
export type TranslationCatalogs = Readonly<Record<string, TranslationCatalog>>;
