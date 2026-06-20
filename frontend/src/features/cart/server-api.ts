import { cookies } from "next/headers";
import { fetchJson } from "@/lib/fetcher";
import type { GetCartResponse } from "@/features/cart/types";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

export async function getCart(): Promise<GetCartResponse> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  const headers: HeadersInit = {};
  if (accessToken?.value) {
    headers.Cookie = `access_token=${accessToken.value}`;
  }

  return fetchJson<GetCartResponse>("/cart", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers,
  });
}
