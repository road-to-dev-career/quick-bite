import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { CartPageClient } from "@/features/cart/components/cart-page-client";
import { getCart } from "@/features/cart/server-api";
import { ApiError } from "@/lib/fetcher";

export default async function CartPage() {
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
        <CartPageClient initialCart={response.cart} />
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }

    const isEmptyCart = error instanceof ApiError && error.status === 404;

    return (
      <main className="page-shell">
        <section className={isEmptyCart ? "empty-state" : "error-state"}>
          <h1 style={{ margin: "0 0 10px", fontSize: "32px" }}>カート</h1>
          <p
            style={{
              margin: 0,
              color: isEmptyCart ? "var(--muted)" : "inherit",
              lineHeight: 1.7,
            }}
          >
            {isEmptyCart
              ? "まだ商品が入っていません。店舗詳細から商品を追加してください。"
              : "カートの取得に失敗しました。"}
          </p>
        </section>
      </main>
    );
  }
}
