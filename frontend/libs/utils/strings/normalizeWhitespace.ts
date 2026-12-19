import type { NormalizeWhitespace } from "./types/normalizeWhitespace";

export const normalizeWhitespace: NormalizeWhitespace = (value): string => value.trim().replace(/\s+/gu, " ");
