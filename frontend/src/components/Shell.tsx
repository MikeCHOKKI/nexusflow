import {
  ChartBar, CreditCard, MoonStars, Package, Receipt, SignOut, SunDim, Users, type Icon,
} from "@phosphor-icons/react";
import type { ReactNode } from "react";
import { useTheme } from "../hooks/useTheme";
import type { User } from "../lib/api";
import Wordmark from "./Wordmark";

export type PageKey = "tableau-de-bord" | "produits" | "commandes" | "paiements" | "utilisateurs";

const pages: { key: PageKey; label: string; icon: Icon; adminOnly?: boolean }[] = [
  { key: "tableau-de-bord", label: "Tableau de bord", icon: ChartBar, adminOnly: true },
  { key: "produits", label: "Produits", icon: Package },
  { key: "commandes", label: "Commandes", icon: Receipt },
  { key: "paiements", label: "Paiements", icon: CreditCard },
  { key: "utilisateurs", label: "Utilisateurs", icon: Users, adminOnly: true },
];

/** Le serveur vérifie les droits de son côté : ici, on évite seulement des pages vides. */
export const pagesFor = (user: User) => pages.filter((page) => user.isAdmin || !page.adminOnly);

interface ShellProps {
  user: User;
  page: PageKey;
  onLogout: () => void;
  children: ReactNode;
}

const railButton =
  "grid size-11 place-items-center rounded-md text-rail-faint hover:bg-rail-line hover:text-rail-ink";

export default function Shell({ user, page, onLogout, children }: ShellProps) {
  const { dark, toggle } = useTheme();
  return (
    <div className="min-h-dvh md:grid md:grid-cols-[15rem_1fr]">
      <div className="flex flex-col bg-rail text-rail-ink md:sticky md:top-0 md:h-dvh">
        <div className="hidden px-6 pb-8 pt-7 md:block">
          <Wordmark />
        </div>
        <nav aria-label="Pages" className="flex overflow-x-auto px-2 [scrollbar-width:none] md:flex-col md:gap-1 md:px-3">
          {pagesFor(user).map(({ key, label, icon: PageIcon }) => (
            <a
              key={key}
              href={`#/${key}`}
              aria-current={page === key ? "page" : undefined}
              className={`flex min-h-12 shrink-0 items-center gap-3 border-b-3 px-3 font-medium md:min-h-11 md:rounded-md md:border-b-0 ${
                page === key
                  ? "border-accent text-rail-ink md:bg-accent md:text-on-accent"
                  : "border-transparent text-rail-faint hover:text-rail-ink md:hover:bg-rail-line"
              }`}
            >
              <PageIcon size={20} aria-hidden />
              {label}
            </a>
          ))}
        </nav>
        <div className="order-first flex items-center gap-1 border-b border-rail-line px-4 py-2 md:order-none md:mt-auto md:border-b-0 md:border-t md:py-4">
          <div className="min-w-0 flex-1">
            <p className="truncate font-semibold">{user.name}</p>
            <p className="truncate text-sm text-rail-faint">{user.isAdmin ? "Administrateur" : "Client"}</p>
          </div>
          <button className={railButton} onClick={toggle} aria-label={dark ? "Thème clair" : "Thème sombre"}>
            {dark ? <SunDim size={20} /> : <MoonStars size={20} />}
          </button>
          <button className={railButton} onClick={onLogout} aria-label="Se déconnecter">
            <SignOut size={20} />
          </button>
        </div>
      </div>
      <main className="mx-auto grid w-full min-w-0 max-w-6xl content-start gap-6 px-4 py-6 md:px-10 md:py-9">
        {children}
      </main>
    </div>
  );
}
