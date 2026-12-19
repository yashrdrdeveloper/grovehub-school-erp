import { HTTP_ERROR_KIND } from "./types/httpError";
import type { HttpErrorKind, SafeErrorDetail } from "./types/httpError";
export declare class HttpError extends Error {
    readonly kind: HttpErrorKind;
    readonly status: number | undefined;
    readonly detail: SafeErrorDetail | undefined;
    constructor(kind: HttpErrorKind, message: string, status?: number, detail?: SafeErrorDetail, cause?: unknown);
}
export declare const isHttpError: (value: unknown) => value is HttpError;
export declare const isAbortFailure: (value: unknown) => boolean;
export { HTTP_ERROR_KIND };
