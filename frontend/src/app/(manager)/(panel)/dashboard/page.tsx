import Link from "next/link";

export default function DashboardPage() {
  return (
    <div>
      <h1 className="text-2xl font-semibold tracking-tight">
        Manager Dashboard
      </h1>
      <p className="mt-2 text-gray-600">
        Configure your business and connect your channels.
      </p>

      <div className="mt-8 grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3">
        <div className="rounded-2xl bg-white p-6 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Connect WhatsApp
          </h2>
          <p className="mt-1 text-sm text-gray-600">
            Link your WhatsApp number to start receiving automatic bookings.
          </p>
          <Link
            href="/dashboard/whatsapp"
            className="mt-4 inline-flex h-12 items-center justify-center rounded-full bg-black px-6 text-sm font-medium text-white transition-colors hover:bg-zinc-800"
          >
            Go to connection
          </Link>
        </div>

        <div className="rounded-2xl bg-white p-6 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">
            Professionals
          </h2>
          <p className="mt-1 text-sm text-gray-600">
            Add barbers, manicures, or any service provider.
          </p>
          <Link
            href="/dashboard/professionals"
            className="mt-4 inline-flex h-12 items-center justify-center rounded-full bg-black px-6 text-sm font-medium text-white transition-colors hover:bg-zinc-800"
          >
            Manage professionals
          </Link>
        </div>

        <div className="rounded-2xl bg-white p-6 shadow-sm">
          <h2 className="text-lg font-semibold tracking-tight">Services</h2>
          <p className="mt-1 text-sm text-gray-600">
            Add services, prices, duration and reminder rules.
          </p>
          <Link
            href="/dashboard/services"
            className="mt-4 inline-flex h-12 items-center justify-center rounded-full bg-black px-6 text-sm font-medium text-white transition-colors hover:bg-zinc-800"
          >
            Manage services
          </Link>
        </div>
      </div>
    </div>
  );
}
