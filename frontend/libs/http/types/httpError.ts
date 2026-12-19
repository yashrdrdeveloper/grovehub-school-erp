export const HTTP_ERROR_KIND = {
  ABORTED: "aborted",
  HTTP: "http",
  NETWORK: "network",
  RESPONSE: "response",
} as const;

export type HttpErrorKind = (typeof HTTP_ERROR_KIND)[keyof typeof HTTP_ERROR_KIND];

export interface SafeErrorDetail {
  code?: string | undefined;
  message?: string | undefined;
}
