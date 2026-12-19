import { HttpError, isAbortFailure, HTTP_ERROR_KIND } from "./httpError";
import { buildRequestUrl } from "./helpers/buildRequestUrl";
import { getSafeErrorDetail } from "./helpers/getSafeErrorDetail";
import type { HttpClient, HttpClientConfig, HttpRequestOptions, HttpMethod, ResponseDecoder } from "./types/httpClient";

const parseResponseBody = async (response: Response): Promise<unknown> => {
  if (response.status === 204) return undefined;
  const text = await response.text();
  if (text.trim() === "") return undefined;
  try {
    const payload: unknown = JSON.parse(text);
    return payload;
  } catch (error) {
    if (!response.ok) return undefined;
    throw new HttpError(HTTP_ERROR_KIND.RESPONSE, "The server returned an invalid JSON response", response.status, undefined, error);
  }
};

const createHeaders = async (config: HttpClientConfig, options: HttpRequestOptions, body: unknown): Promise<Headers> => {
  const headers = new Headers(options.headers);
  if (body !== undefined && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");
  if (!headers.has("Accept")) headers.set("Accept", "application/json");
  const correlationId = config.getCorrelationId?.();
  if (correlationId && !headers.has("X-Correlation-Id")) headers.set("X-Correlation-Id", correlationId);
  if (config.csrf) {
    const token = await config.csrf.getToken();
    if (token) headers.set(config.csrf.headerName, token);
  }
  return headers;
};

const sendRequest = async <ResponseData>(config: HttpClientConfig, method: HttpMethod, path: string, body: unknown, decode: ResponseDecoder<ResponseData>, options: HttpRequestOptions = {}): Promise<ResponseData> => {
  const url = buildRequestUrl(config.baseUrl, path, options.query);
  const headers = await createHeaders(config, options, body);
  const fetcher = config.fetcher ?? fetch;
  let response: globalThis.Response;
  try {
    const requestInit: RequestInit = {
      method,
      headers,
      ...(options.credentials ?? config.credentials ? { credentials: options.credentials ?? config.credentials } : {}),
      ...(options.signal ? { signal: options.signal } : {}),
      ...(body === undefined ? {} : { body: JSON.stringify(body) }),
    };
    response = await fetcher(url, requestInit);
  } catch (error) {
    const kind = isAbortFailure(error) ? HTTP_ERROR_KIND.ABORTED : HTTP_ERROR_KIND.NETWORK;
    throw new HttpError(kind, kind === HTTP_ERROR_KIND.ABORTED ? "Request was cancelled" : "Network request failed", undefined, undefined, error);
  }
  const payload = await parseResponseBody(response);
  if (!response.ok) {
    const detail = getSafeErrorDetail(payload);
    throw new HttpError(HTTP_ERROR_KIND.HTTP, detail?.message ?? `Request failed with status ${response.status}`, response.status, detail);
  }
  try {
    return decode(payload);
  } catch (error) {
    if (error instanceof HttpError) throw error;
    throw new HttpError(HTTP_ERROR_KIND.RESPONSE, "The server response did not match the expected contract", response.status, undefined, error);
  }
};

export const createHttpClient = (config: HttpClientConfig): HttpClient => {
  const get: HttpClient["get"] = (path, decode, options) => sendRequest(config, "GET", path, undefined, decode, options);
  const post: HttpClient["post"] = (path, body, decode, options) => sendRequest(config, "POST", path, body, decode, options);
  const patch: HttpClient["patch"] = (path, body, decode, options) => sendRequest(config, "PATCH", path, body, decode, options);
  const put: HttpClient["put"] = (path, body, decode, options) => sendRequest(config, "PUT", path, body, decode, options);
  const deleteRequest: HttpClient["delete"] = (path, decode, options) => sendRequest(config, "DELETE", path, undefined, decode, options);
  return { get, post, patch, put, delete: deleteRequest };
};
