import { NextResponse } from "next/server";

export async function POST() {
  const response = new NextResponse(
    JSON.stringify({ message: "Logout successful" }),
    {
      status: 200,
      headers: {
        "Content-Type": "application/json",
      },
    },
  );

  response.cookies.set({
    name: "access_token",
    value: "",
    path: "/",
    httpOnly: true,
    expires: new Date(0),
    maxAge: 0,
  });

  return response;
}
