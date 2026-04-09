import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { AppServicesProvider } from "./app/AppServicesContext";
import { createDefaultAppServices } from "./app/createAppServices";
import "./index.css";

const services = createDefaultAppServices();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <AppServicesProvider services={services}>
      <BrowserRouter>
        <main style={{ padding: "2rem" }}>
          <h1 style={{ color: "var(--text)", fontWeight: 600, margin: 0 }}>Recrutamento & Seleção</h1>
        </main>
      </BrowserRouter>
    </AppServicesProvider>
  </React.StrictMode>
);
