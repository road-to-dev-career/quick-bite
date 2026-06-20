import { cookies } from "next/headers";
import { fetchJson } from "@/lib/fetcher";
import type { OrderDetail, OrderListItem } from "@/features/order/types";
import type {
  OwnerStore,
  OwnerStoreMenusResponse,
} from "@/features/store-owner/types";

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

export async function getStoreOrders(): Promise<OrderListItem[]> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OrderListItem[]>("/store/orders", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}

export async function getStoreOrder(orderId: string): Promise<OrderDetail> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OrderDetail>(`/store/orders/${orderId}`, {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}

export async function getOwnStore(): Promise<OwnerStore> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OwnerStore>("/store", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}

export async function getStoreMenus(): Promise<OwnerStoreMenusResponse> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OwnerStoreMenusResponse>("/store/menus", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}
