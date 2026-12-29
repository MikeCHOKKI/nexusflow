import { count } from "../lib/format";

const dayName = new Intl.DateTimeFormat("fr-FR", { weekday: "short", day: "numeric", timeZone: "UTC" });

/** Une seule série de sept barres : le nombre est écrit sur chacune, sans axe. */
export default function OrdersChart({ days }: { days: { date: string; count: number }[] }) {
  const highest = Math.max(1, ...days.map((d) => d.count));
  return (
    <ol className="grid h-56 auto-cols-fr grid-flow-col gap-2">
      {days.map((d) => (
        <li key={d.date} className="group grid grid-rows-[1fr_auto] gap-2 text-center">
          <div className="flex flex-col justify-end border-b border-control">
            <span className={d.count ? "font-semibold" : "text-ink-faint"}>{count(d.count)}</span>
            <div
              className="mx-auto w-full max-w-10 rounded-t bg-bar group-hover:opacity-80"
              style={{ height: `${(d.count / highest) * 80}%` }}
            />
          </div>
          <time dateTime={d.date} className="text-sm text-ink-soft">
            {dayName.format(new Date(d.date))}
          </time>
        </li>
      ))}
    </ol>
  );
}
