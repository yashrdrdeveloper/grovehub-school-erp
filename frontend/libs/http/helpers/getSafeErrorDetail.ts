import type { SafeErrorDetail } from "../types/httpError";

const readString = (record: object, key: string): string | undefined => {
  if (!(key in record)) return undefined;
  const value: unknown = Reflect.get(record, key);
  if (typeof value !== "string") return undefined;
  if (/\b(?:password|token|secret|authorization|cookie)\b/iu.test(value)) return undefined;
  return value.replace(/[\r\n\t]/gu, " ").slice(0, 240);
};

export const getSafeErrorDetail = (value: unknown): SafeErrorDetail | undefined => {
  if (typeof value !== "object" || value === null || Array.isArray(value)) return undefined;
  const code = readString(value, "errorCode") ?? readString(value, "code");
  const message = readString(value, "errorMessage") ?? readString(value, "message");
  return code || message ? { code, message } : undefined;
};
