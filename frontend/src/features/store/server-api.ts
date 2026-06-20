import { cookies } from "next/headers";
import { fetchJson } from "@/lib/fetcher";
import type {
  StoreDetailResponse,
  StoreListResponse,
} from "@/features/store/types";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

function buildHeaders(accessToken?: string): HeadersInit {
  if (!accessToken) {
    return {};
  }

  return {
    Cookie: `access_token=${accessToken}`,
  };
}

export async function getStores(): Promise<StoreListResponse> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<StoreListResponse>("/stores", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}

export async function getStore(storeId: string): Promise<StoreDetailResponse> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<StoreDetailResponse>(`/stores/${storeId}`, {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}
