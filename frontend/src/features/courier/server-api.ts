import { cookies } from "next/headers";
import { fetchJson } from "@/lib/fetcher";
import type { OrderDetail, OrderListItem } from "@/features/order/types";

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

export async function getCourierOrders(): Promise<OrderListItem[]> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OrderListItem[]>("/courier/orders", {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}

export async function getCourierOrder(orderId: string): Promise<OrderDetail> {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  return fetchJson<OrderDetail>(`/courier/orders/${orderId}`, {
    baseUrl: backendBaseUrl,
    cache: "no-store",
    headers: buildHeaders(accessToken?.value),
  });
}
