// Minimal typed API client for all three apps.

export class ApiError extends Error {
  status: number;
  constructor(status: number, message: string) {
    super(message);
    this.status = status;
  }
}

export class ApiClient {
  baseUrl: string;
  private token: string | null = null;
  private storageKey: string;

  constructor(baseUrl: string, storageKey = "mf_token") {
    this.baseUrl = baseUrl.replace(/\/$/, "");
    this.storageKey = storageKey;
    if (typeof window !== "undefined") {
      this.token = window.localStorage.getItem(storageKey);
    }
  }

  setToken(token: string | null) {
    this.token = token;
    if (typeof window !== "undefined") {
      if (token) window.localStorage.setItem(this.storageKey, token);
      else window.localStorage.removeItem(this.storageKey);
    }
  }

  getToken() {
    return this.token;
  }

  async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const headers: Record<string, string> = {};
    if (body !== undefined) headers["Content-Type"] = "application/json";
    if (this.token) headers["Authorization"] = `Bearer ${this.token}`;

    const res = await fetch(`${this.baseUrl}${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });

    const text = await res.text();
    const data = text ? JSON.parse(text) : null;
    if (!res.ok) {
      throw new ApiError(res.status, data?.error || res.statusText);
    }
    return data as T;
  }

  // upload posts multipart form data (e.g. an image file). The browser sets the
  // multipart Content-Type/boundary, so we must not set it ourselves.
  async upload<T>(path: string, form: FormData): Promise<T> {
    const headers: Record<string, string> = {};
    if (this.token) headers["Authorization"] = `Bearer ${this.token}`;
    const res = await fetch(`${this.baseUrl}${path}`, {
      method: "POST",
      headers,
      body: form,
    });
    const text = await res.text();
    const data = text ? JSON.parse(text) : null;
    if (!res.ok) {
      throw new ApiError(res.status, data?.error || res.statusText);
    }
    return data as T;
  }

  get<T>(path: string) {
    return this.request<T>("GET", path);
  }
  post<T>(path: string, body?: unknown) {
    return this.request<T>("POST", path, body ?? {});
  }
  put<T>(path: string, body?: unknown) {
    return this.request<T>("PUT", path, body ?? {});
  }
  patch<T>(path: string, body?: unknown) {
    return this.request<T>("PATCH", path, body ?? {});
  }
  del<T>(path: string) {
    return this.request<T>("DELETE", path);
  }
}

export const API_BASE =
  (typeof process !== "undefined" && process.env.NEXT_PUBLIC_API_BASE) ||
  "http://localhost:8080";

// mediaUrl resolves an uploaded image path (served by the API at /uploads/…)
// against the API origin. Absolute URLs (e.g. seed photos) pass through.
export function mediaUrl(u?: string | null): string {
  if (!u) return "";
  if (u.startsWith("/uploads")) return `${API_BASE}${u}`;
  return u;
}
