import { HTTP_ERROR_KIND } from "./types/httpError";
import type { HttpErrorKind, SafeErrorDetail } from "./types/httpError";

export class HttpError extends Error {
  public readonly kind: HttpErrorKind;
  public readonly status: number | undefined;
  public readonly detail: SafeErrorDetail | undefined;

  public constructor(kind: HttpErrorKind, message: string, status?: number, detail?: SafeErrorDetail, cause?: unknown) {
    super(message, { cause });
    this.name = "HttpError";
    this.kind = kind;
    this.status = status;
    this.detail = detail;
  }
}

export const isHttpError = (value: unknown): value is HttpError => value instanceof HttpError;
export const isAbortFailure = (value: unknown): boolean => value instanceof Error && value.name === "AbortError";
export { HTTP_ERROR_KIND };
