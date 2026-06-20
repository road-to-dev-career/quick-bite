import { cookies } from "next/headers";
import { NextResponse } from "next/server";

const backendBaseUrl =
  process.env.BACKEND_INTERNAL_URL ?? "http://backend:8080";

export async function GET() {
  const cookieStore = await cookies();
  const accessToken = cookieStore.get("access_token");

  const headers: HeadersInit = {};
  if (accessToken?.value) {
    headers.Cookie = `access_token=${accessToken.value}`;
  }

  const response = await fetch(`${backendBaseUrl}/cart`, {
    method: "GET",
    headers,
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
