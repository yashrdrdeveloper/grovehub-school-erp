import { interpolate } from "./useInternationalization.interpolate";
export const createTranslator = (catalog) => (message, values) => interpolate(catalog[message] ?? message, values);
