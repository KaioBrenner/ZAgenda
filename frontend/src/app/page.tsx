import Link from "next/link";

export default function Home() {
  return (
    <div className="flex flex-1 flex-col items-center justify-center bg-zinc-50 px-6 dark:bg-black">
      <main className="w-full max-w-xl rounded-2xl bg-white p-10 shadow-sm dark:bg-black">
        <h1 className="text-center text-3xl font-semibold tracking-tight text-black dark:text-zinc-50">
          Zagenda
        </h1>
        <p className="mt-3 text-center text-zinc-600 dark:text-zinc-400">
          Choose an area to explore.
        </p>
        <div className="mt-8 flex flex-col gap-4 sm:flex-row sm:justify-center">
          <Link
            href="/login"
            className="inline-flex h-12 items-center justify-center rounded-full bg-black px-8 text-sm font-medium text-white transition-colors hover:bg-zinc-800 dark:bg-white dark:text-black dark:hover:bg-zinc-200"
          >
            Manager area
          </Link>
          <Link
            href="/sample-tenant"
            className="inline-flex h-12 items-center justify-center rounded-full border border-zinc-200 px-8 text-sm font-medium text-black transition-colors hover:bg-zinc-100 dark:border-zinc-800 dark:text-zinc-50 dark:hover:bg-zinc-900"
          >
            Booking flow
          </Link>
        </div>
      </main>
    </div>
  );
}
