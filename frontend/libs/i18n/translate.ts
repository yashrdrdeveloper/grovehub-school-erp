import { createTranslator } from "./helpers/createTranslator";
import { EMPTY_TRANSLATION_CATALOG } from "./constants/locale";
import type { Translate } from "./types/translate";

const DEFAULT_TRANSLATOR = createTranslator(EMPTY_TRANSLATION_CATALOG);

export const __: Translate = (message, values): string => {
  if (values === undefined) return DEFAULT_TRANSLATOR(message);
  if (typeof values === "object") return DEFAULT_TRANSLATOR(message, values);
  return DEFAULT_TRANSLATOR(message, values);
};
