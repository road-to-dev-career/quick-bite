type FetchJsonOptions = RequestInit & {
  baseUrl?: string;
};

type ErrorPayload = {
  code?: string;
  message?: string;
  error?: string;
};

export const SESSION_EXPIRED_MESSAGE =
  "セッションの有効期限が切れました。もう一度ログインしてください。";

export class ApiError extends Error {
  status: number;
  code?: string;
  rawBody?: string;

  constructor(message: string, status: number, code?: string, rawBody?: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.rawBody = rawBody;
  }
}

export async function fetchJson<T>(
  path: string,
  options: FetchJsonOptions = {},
): Promise<T> {
  const { response, rawBody } = await fetchWithBody(path, options);

  if (!response.ok) {
    throw buildApiError(response.status, rawBody);
  }

  if (!rawBody.trim()) {
    return {} as T;
  }

  return JSON.parse(rawBody) as T;
}

export async function fetchNoContent(
  path: string,
  options: FetchJsonOptions = {},
): Promise<void> {
  const { response, rawBody } = await fetchWithBody(path, options);

  if (!response.ok) {
    throw buildApiError(response.status, rawBody);
  }
}

async function fetchWithBody(
  path: string,
  options: FetchJsonOptions,
): Promise<{ response: Response; rawBody: string }> {
  const { baseUrl = "", headers, ...rest } = options;

  const response = await fetch(`${baseUrl}${path}`, {
    ...rest,
    headers: {
      "Content-Type": "application/json",
      ...headers,
    },
  });

  const rawBody = await response.text();
  return { response, rawBody };
}

function parseErrorPayload(rawBody: string): ErrorPayload | null {
  if (!rawBody.trim()) {
    return null;
  }

  try {
    return JSON.parse(rawBody) as ErrorPayload;
  } catch {
    const duplicatedSeparator = rawBody.search(/}\s*{/);
    if (duplicatedSeparator !== -1) {
      const firstJson = rawBody.slice(0, duplicatedSeparator + 1);
      try {
        return JSON.parse(firstJson) as ErrorPayload;
      } catch {
        return null;
      }
    }
    return null;
  }
}

function buildApiError(status: number, rawBody: string): ApiError {
  const payload = parseErrorPayload(rawBody);
  return new ApiError(
    payload?.message || payload?.error || `Request failed: ${status}`,
    status,
    payload?.code,
    rawBody,
  );
}

export function getClientErrorMessage(
  error: unknown,
  fallbackMessage: string,
): string {
  if (error instanceof ApiError && error.status === 401) {
    return SESSION_EXPIRED_MESSAGE;
  }

  if (error instanceof Error && error.message.trim()) {
    return error.message;
  }

  return fallbackMessage;
}
