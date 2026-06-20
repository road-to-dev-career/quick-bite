import Link from "next/link";
import { cookies } from "next/headers";
import { redirect } from "next/navigation";
import { OrderDetail } from "@/components/order/order-detail";
import { CourierOrderActions } from "@/features/courier/components/courier-order-actions";
import { getCourierOrder } from "@/features/courier/server-api";
import { ApiError } from "@/lib/fetcher";

type CourierOrderDetailPageProps = {
  params: Promise<{
    orderId: string;
  }>;
};

export default async function CourierOrderDetailPage({
  params,
}: CourierOrderDetailPageProps) {
  const cookieStore = await cookies();
  const token = cookieStore.get("access_token");

  if (!token?.value) {
    redirect("/login");
  }

  const { orderId } = await params;
  const order = await getCourierOrder(orderId).catch((error) => {
    if (error instanceof ApiError && error.status === 401) {
      redirect("/login");
    }
    return null;
  });
  if (!order) {
    redirect("/courier/orders");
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
        <Link href="/courier/orders" style={{ color: "var(--primary)", fontSize: "14px", fontWeight: 600 }}>
          配達可能注文一覧へ戻る
        </Link>
      </div>
      <div style={{ marginBottom: "20px" }}>
        <CourierOrderActions orderId={order.id} currentStatus={order.status} />
      </div>
      <OrderDetail order={order} />
    </main>
  );
}
