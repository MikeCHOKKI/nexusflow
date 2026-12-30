import { CheckCircle, WarningCircle, XCircle } from "@phosphor-icons/react";
import type { ServiceState } from "../lib/api";

const DEPENDENCIES: Record<string, string> = {
  postgres: "base de données",
  redis: "Redis",
  smtp: "serveur d'e-mails",
};
const LOOKS = {
  up: { Icon: CheckCircle, color: "text-ok" },
  degraded: { Icon: WarningCircle, color: "text-wait" },
  down: { Icon: XCircle, color: "text-danger" },
};

/** Ce qui ne va pas, ou null si tout va bien. */
function problem({ status, missing }: ServiceState): string | null {
  if (status === "up") return null;
  if (missing.length === 0) return "Ne répond pas";
  const names = missing.map((name) => DEPENDENCIES[name] ?? name).join(" et ");
  if (status === "degraded") return `Fonctionne sans ${names}`;
  return `En panne : ${names} injoignable${missing.length > 1 ? "s" : ""}`;
}

export default function ServiceList({ services }: { services: ServiceState[] }) {
  return (
    <ul className="grid gap-3">
      {services.map((service) => {
        const { Icon, color } = LOOKS[service.status];
        const trouble = problem(service);
        return (
          <li key={service.name} className="flex flex-wrap items-center gap-x-2.5">
            <Icon size={20} weight="fill" className={`shrink-0 ${color}`} aria-hidden />
            <span className="flex-1">{service.name}</span>
            {trouble ? (
              <span className={`basis-full pl-7.5 text-sm font-semibold ${color}`}>{trouble}</span>
            ) : (
              <span className="text-ink-soft">{service.latencyMs || "< 1"} ms</span>
            )}
          </li>
        );
      })}
    </ul>
  );
}
