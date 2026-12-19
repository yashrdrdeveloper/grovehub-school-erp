export declare const HTTP_ERROR_KIND: {
    readonly ABORTED: "aborted";
    readonly HTTP: "http";
    readonly NETWORK: "network";
    readonly RESPONSE: "response";
};
export type HttpErrorKind = (typeof HTTP_ERROR_KIND)[keyof typeof HTTP_ERROR_KIND];
export interface SafeErrorDetail {
    code?: string | undefined;
    message?: string | undefined;
}
