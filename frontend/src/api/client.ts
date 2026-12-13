import { getToken } from "@clerk/react";

export const API_URL =
  import.meta.env.VITE_API_URL ??
  "http://localhost:8080";

/** A request that failed. A status of 0 means the server was not reached. */
export class ApiError extends Error {
  readonly status: number;
  /** The explanation in the response body, if any. */
  readonly detail: string;

  constructor(status: number, detail = "") {
    super(`API Error: ${status}`);
    this.name = "ApiError";
    this.status = status;
    this.detail = detail;
  }
}

export async function apiClient<T>(
  endpoint: string,
  options?: RequestInit,
): Promise<T> {

  const token = await getToken();
  // The browser has to set the content type of form data itself, since it
  // carries the multipart boundary.
  const isFormData = options?.body instanceof FormData;

  let response: Response;

  try {
    response = await fetch(
      `${API_URL}${endpoint}`,
      {
        ...options,
        headers: {
          ...(isFormData ? {} : { "Content-Type": "application/json" }),
          ...options?.headers,
          ...(token ? { Authorization: `Bearer ${token}` } : {}),
        },
      },
    );
  } catch {
    throw new ApiError(0);
  }

  if (!response.ok) {
    throw new ApiError(
      response.status,
      await response.text().catch(() => ""),
    );
  }

  const text = await response.text();

  if (!text) {
    return undefined as T;
  }

  try {
    return JSON.parse(text);
  } catch {
    throw new Error(
      "Invalid JSON response from API",
    );
  }
}
