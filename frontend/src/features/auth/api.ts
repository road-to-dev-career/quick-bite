import type { LoginRequest, LoginResponse } from "@/features/auth/types";
import { fetchJson, fetchNoContent } from "@/lib/fetcher";

export async function login(input: LoginRequest): Promise<LoginResponse> {
  return fetchJson<LoginResponse>("/api/auth/login", {
    method: "POST",
    credentials: "include",
    body: JSON.stringify(input),
  });
}

export async function logout(): Promise<void> {
  await fetchNoContent("/api/auth/logout", {
    method: "POST",
    credentials: "include",
  });
}
