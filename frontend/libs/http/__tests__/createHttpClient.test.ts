import { describe, expect, it, vi } from "vitest";
import { createHttpClient } from "../createHttpClient";
import { HTTP_ERROR_KIND } from "../types/httpError";
import { HttpError } from "../httpError";

const decodeObject = (value: unknown): { ok: boolean } => {
  if (typeof value !== "object" || value === null || !("ok" in value) || typeof value.ok !== "boolean") throw new TypeError("invalid contract");
  return { ok: value.ok };
};

const response = (status: number, body = "", headers?: HeadersInit): Response => new Response(status === 204 ? null : body, { status, headers });

describe("createHttpClient", () => {
  it("encodes query and adds correlation, CSRF and credential policy", async () => {
    const fetcher = vi.fn<typeof fetch>().mockResolvedValue(response(200, '{"ok":true}', { "content-type": "application/json" }));
    const client = createHttpClient({ baseUrl: "https://api.example.test/root/", credentials: "include", getCorrelationId: () => "trace-1", csrf: { headerName: "X-CSRF-Token", getToken: () => "token" }, fetcher });
    await expect(client.get("people", decodeObject, { query: { term: "a b&c", active: true, skip: undefined } })).resolves.toEqual({ ok: true });
    const [url, init] = fetcher.mock.calls[0] ?? [];
    expect(String(url)).toBe("https://api.example.test/root/people?term=a+b%26c&active=true");
    const headers = new Headers(init?.headers);
    expect(headers.get("X-Correlation-Id")).toBe("trace-1");
    expect(headers.get("X-CSRF-Token")).toBe("token");
    expect(init?.credentials).toBe("include");
  });

  it("accepts empty successful responses when the decoder accepts undefined", async () => {
    const client = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockResolvedValue(response(204)) });
    await expect(client.delete("resource", (body) => body)).resolves.toBeUndefined();
  });

  it("preserves HTTP status for a non-JSON server error", async () => {
    const client = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockResolvedValue(response(502, "upstream down")) });
    await expect(client.get("resource", decodeObject)).rejects.toMatchObject({ kind: HTTP_ERROR_KIND.HTTP, status: 502 });
  });

  it("redacts unsafe response details", async () => {
    const client = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockResolvedValue(response(401, '{"message":"invalid credentials","token":"secret"}')) });
    await expect(client.get("resource", decodeObject)).rejects.toMatchObject({ kind: HTTP_ERROR_KIND.HTTP, status: 401, message: "invalid credentials", detail: { message: "invalid credentials" } });
  });

  it("normalizes cancellation and network failures", async () => {
    const aborted = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockRejectedValue(new DOMException("stop", "AbortError")) });
    await expect(aborted.get("resource", decodeObject)).rejects.toBeInstanceOf(HttpError);
    await expect(aborted.get("resource", decodeObject)).rejects.toMatchObject({ kind: HTTP_ERROR_KIND.ABORTED });
    const network = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockRejectedValue(new Error("offline")) });
    await expect(network.get("resource", decodeObject)).rejects.toMatchObject({ kind: HTTP_ERROR_KIND.NETWORK });
  });

  it("rejects successful responses outside the response contract", async () => {
    const client = createHttpClient({ baseUrl: "https://api.example.test", fetcher: vi.fn<typeof fetch>().mockResolvedValue(response(200, "{}")) });
    await expect(client.get("resource", decodeObject)).rejects.toMatchObject({ kind: HTTP_ERROR_KIND.RESPONSE, status: 200 });
  });
});
