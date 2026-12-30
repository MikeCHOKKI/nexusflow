import type { FormEvent } from "react";
import ErrorNote from "../components/ErrorNote";
import Wordmark from "../components/Wordmark";
import { useAction } from "../hooks/useRemote";
import { auth, type User } from "../lib/api";

interface LoginPageProps {
  notice?: string;
  onLogin: (user: User) => void;
}

export default function LoginPage({ notice, onLogin }: LoginPageProps) {
  const { busy, error, run } = useAction();

  const submit = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const form = new FormData(e.currentTarget);
    run(() => auth.login(String(form.get("email")).trim(), String(form.get("password"))), onLogin);
  };

  return (
    <main className="grid min-h-dvh md:grid-cols-[5fr_6fr]">
      {/* Les lignes d'un registre, en écho à la direction visuelle. */}
      <div className="flex flex-col justify-between gap-10 bg-rail bg-[repeating-linear-gradient(transparent_0_43px,var(--color-rail-line)_43px_44px)] px-6 py-8 text-rail-ink md:px-12 md:py-14">
        <Wordmark large />
        <p className="max-w-md font-display text-2xl font-medium leading-[44px] md:text-3xl md:leading-[44px]">
          Les produits, les commandes et l'argent encaissé, au même endroit.
        </p>
      </div>
      <div className="flex items-start px-6 py-10 md:items-center md:px-20">
        <form onSubmit={submit} className="grid w-full max-w-sm gap-5">
          <h1 className="text-3xl">Connexion</h1>
          <ErrorNote message={error ?? (busy ? undefined : notice)} />
          <label className="field">
            E-mail
            <input name="email" type="email" autoComplete="username" required autoFocus />
          </label>
          <label className="field">
            Mot de passe
            <input name="password" type="password" autoComplete="current-password" required />
          </label>
          <button className="btn btn-main" disabled={busy}>
            {busy ? "Connexion…" : "Se connecter"}
          </button>
        </form>
      </div>
    </main>
  );
}
