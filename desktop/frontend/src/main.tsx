import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createClient } from "./api";
import { fixtureWorkspace } from "./fixtures";
import "./styles.css";

const root = document.getElementById("root");
if (root) {
  createRoot(root).render(
    <StrictMode>
      <App client={createClient()} workspace={fixtureWorkspace} />
    </StrictMode>,
  );
}
