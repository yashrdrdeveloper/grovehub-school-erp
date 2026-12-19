export type HttpMethod = "GET" | "POST" | "PATCH" | "PUT" | "DELETE";
export type QueryValue = string | number | boolean | null | undefined;
export type QueryParameters = Readonly<Record<string, QueryValue | readonly QueryValue[]>>;
export type ResponseDecoder<Response> = (payload: unknown) => Response;
export interface HttpRequestOptions {
    query?: QueryParameters;
    headers?: HeadersInit;
    signal?: AbortSignal;
    credentials?: RequestCredentials;
}
export interface CsrfPolicy {
    headerName: string;
    getToken: () => string | undefined | Promise<string | undefined>;
}
export interface HttpClientConfig {
    baseUrl: string;
    credentials?: RequestCredentials;
    csrf?: CsrfPolicy;
    getCorrelationId?: () => string | undefined;
    fetcher?: typeof fetch;
}
export interface HttpClient {
    get<Response>(path: string, decode: ResponseDecoder<Response>, options?: HttpRequestOptions): Promise<Response>;
    post<Request, Response>(path: string, body: Request, decode: ResponseDecoder<Response>, options?: HttpRequestOptions): Promise<Response>;
    patch<Request, Response>(path: string, body: Request, decode: ResponseDecoder<Response>, options?: HttpRequestOptions): Promise<Response>;
    put<Request, Response>(path: string, body: Request, decode: ResponseDecoder<Response>, options?: HttpRequestOptions): Promise<Response>;
    delete<Response>(path: string, decode: ResponseDecoder<Response>, options?: HttpRequestOptions): Promise<Response>;
}
