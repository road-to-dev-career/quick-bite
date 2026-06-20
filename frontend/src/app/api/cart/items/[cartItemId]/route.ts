import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

function buildHeaders(accessToken?: string): HeadersInit {
  const headers: HeadersInit = {
    "Content-Type": "application/json",
  };

  if (accessToken) {
    headers.Cookie = `access_token=${accessToken}`;
  }

  return headers;
}

type RouteContext = {
  params: Promise<{
    cartItemId: string;
  }>;
};

export async function PATCH(request: NextRequest, context: RouteContext) {
  const { cartItemId } = await context.params;
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");
  const body = await request.text();

  const response = await fetch(`${backendBaseUrl}/cart/items/${cartItemId}`, {
    method: "PATCH",
    headers: buildHeaders(accessToken?.value),
    body,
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

export async function DELETE(_request: NextRequest, context: RouteContext) {
  const { cartItemId } = await context.params;
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  const response = await fetch(`${backendBaseUrl}/cart/items/${cartItemId}`, {
    method: "DELETE",
    headers: buildHeaders(accessToken?.value),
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
