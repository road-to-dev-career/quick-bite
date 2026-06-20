import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

type RouteContext = {
  params: Promise<{
    orderId: string;
  }>;
};

export async function PATCH(_request: NextRequest, context: RouteContext) {
  const { orderId } = await context.params;
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  const headers: HeadersInit = {};
  if (accessToken?.value) {
    headers.Cookie = `access_token=${accessToken.value}`;
  }

  const response = await fetch(`${backendBaseUrl}/courier/orders/${orderId}/deliver`, {
    method: "PATCH",
    headers,
    cache: "no-store",
  });

  if (response.status === 204) {
    return new NextResponse(null, { status: 204 });
  }

  const responseBody = await response.text();
  return new NextResponse(responseBody, {
    status: response.status,
    headers: {
      "Content-Type": response.headers.get("Content-Type") ?? "application/json",
    },
  });
}
