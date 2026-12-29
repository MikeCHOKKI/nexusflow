import { useCallback, useEffect, useState, type DependencyList } from "react";
import { messageOf } from "../lib/api";

/** Lit des données du serveur et garde l'erreur visible au lieu de l'avaler. */
export function useRemote<T>(load: () => Promise<T>, deps: DependencyList) {
  const [state, setState] = useState<{ data?: T; error?: string; loading: boolean }>({ loading: true });
  const [attempt, setAttempt] = useState(0);
  const reload = useCallback(() => setAttempt((n) => n + 1), []);

  useEffect(() => {
    // Une réponse tardive ne doit pas remplacer celle du filtre suivant.
    let current = true;
    setState((previous) => ({ data: previous.data, loading: true }));
    load().then(
      (data) => current && setState({ data, loading: false }),
      (error) => current && setState({ error: messageOf(error), loading: false }),
    );
    return () => {
      current = false;
    };
  }, [...deps, attempt]);

  return { ...state, reload };
}

/** Envoie une modification. `done` n'est appelé que si le serveur l'a acceptée. */
export function useAction() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string>();

  const run = async <T>(action: () => Promise<T>, done: (result: T) => void) => {
    setBusy(true);
    setError(undefined);
    try {
      done(await action());
    } catch (e) {
      setError(messageOf(e));
    } finally {
      setBusy(false);
    }
  };
  return { busy, error, run };
}
