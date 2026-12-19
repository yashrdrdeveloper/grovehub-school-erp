import { HTTP_ERROR_KIND } from "./types/httpError";
export class HttpError extends Error {
    kind;
    status;
    detail;
    constructor(kind, message, status, detail, cause) {
        super(message, { cause });
        this.name = "HttpError";
        this.kind = kind;
        this.status = status;
        this.detail = detail;
    }
}
export const isHttpError = (value) => value instanceof HttpError;
export const isAbortFailure = (value) => value instanceof Error && value.name === "AbortError";
export { HTTP_ERROR_KIND };
