import { cookies } from "next/headers";
import { NextRequest, NextResponse } from "next/server";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

export async function POST(request: NextRequest) {
  const body = await request.text();
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  const headers: HeadersInit = {
    "Content-Type": "application/json",
  };

  if (accessToken?.value) {
    headers.Cookie = `access_token=${accessToken.value}`;
  }

  const response = await fetch(`${backendBaseUrl}/cart/items`, {
    method: "POST",
    headers,
    body,
    cache: "no-store",
  });

  const responseBody = await response.text();

  return new NextResponse(responseBody, {
    status: response.status,
    headers: {
      "Content-Type": response.headers.get("Content-Type") ?? "application/json",
    },
  });
}
