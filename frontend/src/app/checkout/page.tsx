import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { getCart } from "@/features/cart/server-api";
import { CheckoutClient } from "@/features/order/components/checkout-client";
import { ApiError } from "@/lib/fetcher";

export default async function CheckoutPage() {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  try {
    const response = await getCart();

    return (
      <main
        style={{
          maxWidth: "1120px",
          margin: "0 auto",
          padding: "32px 24px 48px",
        }}
      >
        <CheckoutClient cart={response.cart} />
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    redirect("/cart");
  }
}
