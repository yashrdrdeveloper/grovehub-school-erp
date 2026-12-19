import type { IsAbortError } from "./types/isAbortError";

export const isAbortError: IsAbortError = (value): boolean => {
  return typeof value === "object" && value !== null && "name" in value && value.name === "AbortError";
};
