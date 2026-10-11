import Link from "next/link";

export function DashboardSidebar() {
  return (
    <aside className="w-64 border-r bg-white px-6 py-8">
      <Link href="/" className="text-lg font-semibold tracking-tight">
        Zagenda Manager
      </Link>
      <nav className="mt-8 flex flex-col gap-2">
        <Link
          href="/dashboard"
          className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100"
        >
          Dashboard
        </Link>
        <Link
          href="/dashboard/whatsapp"
          className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100"
        >
          WhatsApp
        </Link>
        <Link
          href="/dashboard/professionals"
          className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100"
        >
          Professionals
        </Link>
        <Link
          href="/dashboard/services"
          className="rounded-lg px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100"
        >
          Services
        </Link>
      </nav>
    </aside>
  );
}
