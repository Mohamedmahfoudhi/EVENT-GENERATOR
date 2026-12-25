export type FieldError = { field: string; code: string; param?: string };

/** An error answered by the API. `code` is stable and is translated by the interface. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    readonly fields: FieldError[] = [],
  ) {
    super(code);
    this.name = "ApiError";
  }
}

type Options = { method?: "GET" | "POST" | "PUT" | "PATCH" | "DELETE"; body?: unknown; signal?: AbortSignal; headers?: Record<string, string> };

/** Calls the API from the browser and returns the parsed body, or undefined when it is empty. */
export async function request<T>(path: string, { method = "GET", body, signal, headers }: Options = {}): Promise<T> {
  const isForm = body instanceof FormData;
  let response: Response;
  try {
    response = await fetch(`/api/v1${path}`, {
      method,
      signal,
      headers: { ...(body && !isForm ? { "Content-Type": "application/json" } : {}), ...headers },
      body: isForm ? body : body ? JSON.stringify(body) : undefined,
    });
  } catch (cause) {
    if (signal?.aborted) throw cause;
    throw new ApiError(0, "network_error");
  }
  const text = await response.text();
  if (!response.ok) throw toApiError(response.status, text);
  return (text ? JSON.parse(text) : undefined) as T;
}

/** Same as request, for endpoints that answer { data: ... }. */
export async function requestData<T>(path: string, options?: Options): Promise<T> {
  return (await request<{ data: T }>(path, options)).data;
}

function toApiError(status: number, text: string) {
  try {
    const { error } = JSON.parse(text);
    return new ApiError(status, error.code, error.fields);
  } catch {
    return new ApiError(status, "internal_error"); // for example a proxy error page
  }
}
