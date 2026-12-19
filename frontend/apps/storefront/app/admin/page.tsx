import type { Metadata } from "next";
import { requireAdmin, getServerApi } from "@/lib/api";
import { PageHeader } from "@/components/common";
import { AdminDashboard } from "@/features/admin/components/admin-dashboard";
import type { AdminStats } from "@nexus/api-client";

export const metadata: Metadata = { title: "Admin dashboard" };

export default async function AdminDashboardPage() {
  await requireAdmin();
  let stats: AdminStats | undefined;
  try {
    const { api } = await getServerApi();
    const { data } = await api.GET("/admin/stats", { params: { query: { days: 14 } } });
    stats = data;
  } catch {
    stats = undefined;
  }

  return (
    <div className="space-y-6">
      <PageHeader title="Dashboard" description="Store performance, operations and recent activity." />
      <AdminDashboard initialStats={stats} />
    </div>
  );
}
