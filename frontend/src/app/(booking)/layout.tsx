import { Suspense } from "react";

export default function BookingLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  return (
    <div className="min-h-full bg-zinc-200">
      <Suspense
        fallback={
          <div className="flex min-h-screen items-center justify-center bg-zinc-200">
            <div
              className="max-w-md rounded-2xl bg-white p-8 text-center shadow-xl"
              role="status"
              aria-live="polite"
            >
              <h1 className="text-lg font-semibold text-zinc-900">
                Loading store…
              </h1>
            </div>
          </div>
        }
      >
        {children}
      </Suspense>
    </div>
  );
}
