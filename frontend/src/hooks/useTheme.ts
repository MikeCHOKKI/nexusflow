import { useState } from "react";

const THEME_KEY = "nexusflow_theme";

function isDark(): boolean {
  const stored = localStorage.getItem(THEME_KEY);
  if (stored) return stored === "dark";
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ?? false;
}

/** À appeler avant le premier affichage, pour ne pas montrer le mauvais thème. */
export function applyTheme(dark = isDark()): void {
  document.documentElement.classList.toggle("dark", dark);
}

export function useTheme() {
  const [dark, setDark] = useState(isDark);
  const toggle = () => {
    localStorage.setItem(THEME_KEY, dark ? "light" : "dark");
    applyTheme(!dark);
    setDark(!dark);
  };
  return { dark, toggle };
}
