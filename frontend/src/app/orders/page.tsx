import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderList } from "@/components/order/order-list";
import { getOrders } from "@/features/order/server-api";
import { ApiError } from "@/lib/fetcher";

type OrdersPageProps = {
  searchParams: Promise<{
    created?: string;
  }>;
};

export default async function OrdersPage({ searchParams }: OrdersPageProps) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const params = await searchParams;
  try {
    const orders = await getOrders();

    return (
      <main className="page-shell">
        <div className="page-header">
          <span className="page-kicker">Orders</span>
          <h1 className="page-title">これまでの注文</h1>
          <p className="page-subtitle">
            配達先やステータス、注文金額をまとめて確認できます。
          </p>
        </div>

        {params.created === "1" ? (
          <div className="success-banner">注文を作成しました。</div>
        ) : null}

        {orders.length === 0 ? (
          <div className="empty-state">まだ注文履歴がありません。</div>
        ) : (
          <OrderList orders={orders} />
        )}
      </main>
    );
  } catch (error) {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    if (error instanceof ApiError && error.status === 404) {
      return (
        <main className="page-shell">
          <div className="empty-state">まだ注文履歴がありません。</div>
        </main>
      );
    }
    return (
      <main className="page-shell">
        <div className="error-state">注文履歴の取得に失敗しました。</div>
      </main>
    );
  }
}
