import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createBackend } from "./api";
import "./styles.css";

const root = document.getElementById("root");
if (root) {
  createBackend().then(({ client, demo }) => {
    createRoot(root).render(
      <StrictMode>
        <App client={client} demo={demo} />
      </StrictMode>,
    );
  });
}
