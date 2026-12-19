import { interpolate } from "./useInternationalization.interpolate";
import type { UseInternationalizationTranslator } from "./types/useInternationalization.translator";

export const createTranslator: UseInternationalizationTranslator = (catalog) => (message, values) =>
  interpolate(catalog[message] ?? message, values);
