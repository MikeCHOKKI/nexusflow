import type { ReactNode } from "react";

export default function PageHeader({ title, note, children }: { title: string; note?: string; children?: ReactNode }) {
  return (
    <header className="flex flex-wrap items-end justify-between gap-4">
      <div>
        <h1 className="text-3xl">{title}</h1>
        {/* Espace réservé : le titre ne bouge pas quand le total arrive. */}
        <p className="mt-1 min-h-6 text-ink-soft">{note}</p>
      </div>
      {children}
    </header>
  );
}
