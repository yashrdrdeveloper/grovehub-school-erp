import difference from "lodash/difference";
import filter from "lodash/filter";
import head from "lodash/head";
import keys from "lodash/keys";
import map from "lodash/map";
import uniq from "lodash/uniq";
import type { UseInternationalizationInterpolate } from "./types/useInternationalization.interpolate";
import type { TranslationValue, TranslationValues } from "../types/translate";

const PLACEHOLDER_PATTERN = /\{\{\s*([A-Za-z][A-Za-z0-9_]*)\s*\}\}/gu;

const getPlaceholderName = (placeholder: RegExpMatchArray): string | undefined => placeholder[1];

const isPlaceholderName = (name: string | undefined): name is string => name !== undefined;

const getPlaceholderNames = (message: string): string[] => {
  const placeholders = [...message.matchAll(PLACEHOLDER_PATTERN)];
  const names = map(placeholders, getPlaceholderName);
  return uniq(filter(names, isPlaceholderName));
};

const getScalarValues = (message: string, value: TranslationValue): TranslationValues => {
  const names = getPlaceholderNames(message);
  const [name] = names;
  if (name === undefined || names.length !== 1) {
    throw new TypeError("A scalar translation value requires exactly one placeholder");
  }
  return { [name]: value };
};

const normalizeValues = (message: string, values?: TranslationValue | TranslationValues): TranslationValues => {
  if (values === undefined) return {};
  if (typeof values === "object" && values !== null) return values;
  return getScalarValues(message, values);
};

const validateValues = (names: string[], values: TranslationValues): void => {
  const valueNames = keys(values);
  const missingName = head(difference(names, valueNames));
  if (missingName !== undefined) {
    throw new TypeError(`Missing translation value for {{${missingName}}}`);
  }
  const unusedName = head(difference(valueNames, names));
  if (unusedName !== undefined) {
    throw new TypeError(`Unused translation value: ${unusedName}`);
  }
};

const createPlaceholderReplacer = (values: TranslationValues) => {
  function replacePlaceholder(_match: string, name: string): string {
    return String(values[name]);
  }
  return replacePlaceholder;
};

export const interpolate: UseInternationalizationInterpolate = (message, input) => {
  const names = getPlaceholderNames(message);
  const values = normalizeValues(message, input);
  validateValues(names, values);
  return message.replace(PLACEHOLDER_PATTERN, createPlaceholderReplacer(values));
};
