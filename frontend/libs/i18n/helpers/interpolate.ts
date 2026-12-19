import filter from "lodash/filter";
import map from "lodash/map";
import type { Interpolate } from "./types/interpolate";
import type { TranslationValue, TranslationValues } from "../types/translate";

const PLACEHOLDER_PATTERN = /\{\{\s*([A-Za-z][A-Za-z0-9_]*)\s*\}\}/gu;

const toValues = (message: string, values?: TranslationValue | TranslationValues): TranslationValues => {
  if (values === undefined) return {};
  if (typeof values !== "object" || values === null) {
    const placeholders = [...message.matchAll(PLACEHOLDER_PATTERN)];
    if (placeholders.length !== 1) throw new TypeError("A scalar translation value requires exactly one placeholder");
    const name = placeholders[0]?.[1];
    if (!name) throw new TypeError("Translation placeholder name is missing");
    return { [name]: values };
  }
  return values;
};

export const interpolate: Interpolate = (message, input): string => {
  const values = toValues(message, input);
  const placeholders = [...message.matchAll(PLACEHOLDER_PATTERN)];
  const names = new Set(filter(map(placeholders, (placeholder) => placeholder[1]), (name): name is string => Boolean(name)));
  for (const name of names) {
    if (!(name in values)) throw new TypeError(`Missing translation value for {{${name}}}`);
  }
  for (const name of Object.keys(values)) {
    if (!names.has(name)) throw new TypeError(`Unused translation value: ${name}`);
  }
  return message.replace(PLACEHOLDER_PATTERN, (_match, name: string) => String(values[name]));
};
