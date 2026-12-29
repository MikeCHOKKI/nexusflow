import { useCallback, useEffect, useState } from "react";
import ErrorNote from "./components/ErrorNote";
import Shell, { pagesFor, type PageKey } from "./components/Shell";
import { auth, clearToken, hasToken, messageOf, onSessionExpired, type User } from "./lib/api";
import DashboardPage from "./pages/DashboardPage";
import LoginPage from "./pages/LoginPage";
import OrdersPage from "./pages/OrdersPage";
import PaymentsPage from "./pages/PaymentsPage";
import ProductsPage from "./pages/ProductsPage";
import UsersPage from "./pages/UsersPage";

type Session =
  | { state: "checking" }
  | { state: "unknown"; error: string } // le serveur est en panne : la session est peut-être bonne
  | { state: "closed"; notice?: string }
  | { state: "open"; user: User };

const views: Record<PageKey, (props: { user: User }) => React.ReactNode> = {
  "tableau-de-bord": DashboardPage,
  produits: ProductsPage,
  commandes: OrdersPage,
  paiements: PaymentsPage,
  utilisateurs: UsersPage,
};

/** La page est dans l'adresse : recharger ou revenir en arrière ne la perd pas. */
function useHash() {
  const [hash, setHash] = useState(window.location.hash);
  useEffect(() => {
    const update = () => setHash(window.location.hash);
    window.addEventListener("hashchange", update);
    return () => window.removeEventListener("hashchange", update);
  }, []);
  return hash.replace("#/", "");
}

export default function App() {
  const hash = useHash();
  const [session, setSession] = useState<Session>(hasToken() ? { state: "checking" } : { state: "closed" });

  const check = useCallback(() => {
    setSession({ state: "checking" });
    auth.me().then(
      (user) => setSession({ state: "open", user }),
      (error) => hasToken() && setSession({ state: "unknown", error: messageOf(error) }),
    );
  }, []);

  useEffect(() => {
    onSessionExpired(() => setSession({ state: "closed", notice: "Votre session a expiré. Reconnectez-vous." }));
    if (hasToken()) check();
  }, [check]);

  if (session.state === "checking") {
    return <p className="grid min-h-dvh place-items-center text-ink-soft">Ouverture de la session…</p>;
  }
  if (session.state === "unknown") {
    return (
      <main className="mx-auto grid min-h-dvh max-w-xl content-center px-4">
        <ErrorNote message={session.error} onRetry={check} />
      </main>
    );
  }
  if (session.state === "closed") {
    return <LoginPage notice={session.notice} onLogin={(user) => setSession({ state: "open", user })} />;
  }

  const { user } = session;
  const allowed = pagesFor(user);
  const page = (allowed.find(({ key }) => key === hash) ?? allowed[0]!).key;
  const View = views[page];
  const logout = () => {
    clearToken();
    setSession({ state: "closed" });
  };
  return (
    <Shell user={user} page={page} onLogout={logout}>
      <View key={page} user={user} />
    </Shell>
  );
}
