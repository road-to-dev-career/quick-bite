import Link from "next/link";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderDetail } from "@/components/order/order-detail";
import { StoreOrderActions } from "@/features/store-owner/components/store-order-actions";
import { getStoreOrder } from "@/features/store-owner/server-api";
import { ApiError } from "@/lib/fetcher";

type StoreOrderDetailPageProps = {
  params: Promise<{
    orderId: string;
  }>;
};

export default async function StoreOrderDetailPage({
  params,
}: StoreOrderDetailPageProps) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const { orderId } = await params;
  const order = await getStoreOrder(orderId).catch((error) => {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    return null;
  });
  if (!order) {
    redirect("/store/orders");
  }

  return (
    <main
      style={{
        maxWidth: "1120px",
        margin: "0 auto",
        padding: "32px 24px 48px",
      }}
    >
      <div style={{ marginBottom: "20px" }}>
        <Link href="/store/orders" style={{ color: "var(--primary)", fontSize: "14px", fontWeight: 600 }}>
          店舗注文一覧へ戻る
        </Link>
      </div>
      <div style={{ marginBottom: "20px" }}>
        <StoreOrderActions orderId={order.id} currentStatus={order.status} />
      </div>
      <OrderDetail order={order} />
    </main>
  );
}
