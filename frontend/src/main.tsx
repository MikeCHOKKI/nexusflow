import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import "@fontsource-variable/bricolage-grotesque";
import "@fontsource-variable/instrument-sans";
import App from "./App";
import { applyTheme } from "./hooks/useTheme";
import "./index.css";

const root = document.getElementById("root");
if (!root) throw new Error("Root element not found");

applyTheme();
createRoot(root).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
