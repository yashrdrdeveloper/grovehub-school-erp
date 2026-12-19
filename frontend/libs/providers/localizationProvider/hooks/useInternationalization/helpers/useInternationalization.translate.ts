import { getActiveTranslator } from "./useInternationalization.activeTranslator";
import type { Translate } from "../types/translate";

export const __: Translate = (message, values) => {
  const translate = getActiveTranslator();
  if (values === undefined) return translate(message);
  return translate(message, values);
};
