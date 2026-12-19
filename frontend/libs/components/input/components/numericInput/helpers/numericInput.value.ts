import type { FormatNumericInputValue, ParseNumericInputValue } from "./types/numericInput.value";

export const formatNumericInputValue: FormatNumericInputValue = (value, formatValue) => {
  if (value === undefined) return "";
  return formatValue(value);
};

export const getNumericInputDecimalSeparator = (formatValue: (value: number) => string): string => {
  const decimalMatch = formatValue(1.1).match(/1([,.])1/u);
  if (decimalMatch === null) return ".";
  return decimalMatch[1] ?? ".";
};

export const formatNumericInputTypingValue = (
  value: number | undefined,
  input: string,
  formatValue: (value: number) => string,
): string => {
  if (value === undefined) return "";
  const decimalSeparator = getNumericInputDecimalSeparator(formatValue);
  const fractionDigits = getNumericInputFractionDigits(input);
  const formattedValue = formatValue(value);
  const decimalPattern = new RegExp(`\\${decimalSeparator}\\d+`, "u");
  if (fractionDigits === undefined) return formattedValue.replace(decimalPattern, "");
  if (decimalPattern.test(formattedValue)) {
    return formattedValue.replace(decimalPattern, `${decimalSeparator}${fractionDigits}`);
  }
  return `${formattedValue}${decimalSeparator}${fractionDigits}`;
};

export const getNumericInputCopyValue = (value: number | undefined): string => {
  if (value === undefined) return "";
  return String(value);
};

export const parseNumericInputValue: ParseNumericInputValue = (value) => {
  const normalizedValue = normalizeNumericInput(value);
  if (normalizedValue === "" || normalizedValue === "-" || normalizedValue === "." || normalizedValue === "-.") return undefined;
  const parsedValue = Number(normalizedValue);
  if (!Number.isFinite(parsedValue)) return undefined;
  return parsedValue;
};

const normalizeNumericInput = (value: string): string => {
  const compactValue = value.trim().replace(/[^\d.,+-]/gu, "");
  const lastComma = compactValue.lastIndexOf(",");
  const lastPeriod = compactValue.lastIndexOf(".");
  if (lastComma !== -1 && lastPeriod !== -1) {
    const decimalSeparator = lastComma > lastPeriod ? "," : ".";
    const groupSeparator = decimalSeparator === "," ? "." : ",";
    return compactValue.replaceAll(groupSeparator, "").replace(decimalSeparator, ".");
  }
  if (lastComma !== -1) {
    if (/^[+-]?\d{1,3}(,\d{3})+$/u.test(compactValue)) return compactValue.replaceAll(",", "");
    return compactValue.replace(",", ".");
  }
  if (lastPeriod !== -1 && /^[+-]?\d{1,3}(\.\d{3})+$/u.test(compactValue)) return compactValue.replaceAll(".", "");
  return compactValue;
};

const getNumericInputFractionDigits = (value: string): string | undefined => {
  const compactValue = value.replace(/[^\d.,+-]/gu, "");
  const lastComma = compactValue.lastIndexOf(",");
  const lastPeriod = compactValue.lastIndexOf(".");
  if (lastComma === -1 && lastPeriod === -1) return undefined;
  if (lastComma !== -1 && lastPeriod !== -1) return compactValue.slice(Math.max(lastComma, lastPeriod) + 1);
  if (/^[+-]?\d{1,3}(,\d{3})+$/u.test(compactValue) || /^[+-]?\d{1,3}(\.\d{3})+$/u.test(compactValue)) return undefined;
  return compactValue.slice(Math.max(lastComma, lastPeriod) + 1);
};
