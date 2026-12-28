import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { createBackend } from "./api";
import "./styles.css";

const root = document.getElementById("root");
if (root) {
  createBackend().then(({ client, workspace }) => {
    createRoot(root).render(
      <StrictMode>
        <App client={client} workspace={workspace} />
      </StrictMode>,
    );
  });
}
