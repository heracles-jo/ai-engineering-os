import Link from "next/link";

import { m } from "@/lib/messages";

export default function NotFound() {
  return (
    <main className="mx-auto max-w-md px-6 py-16 text-slate-900">
      <h1 className="text-xl font-semibold">{m.notFound.title}</h1>
      <p className="mt-4">
        <Link href="/overview" className="text-blue-700 underline">
          {m.notFound.back}
        </Link>
      </p>
    </main>
  );
}
