import React from "react";
import ReactDOM from "react-dom/client";
import { BrowserRouter } from "react-router-dom";
import { AppServicesProvider } from "./app/AppServicesContext";
import { createDefaultAppServices } from "./app/createAppServices";
import { AuthProvider } from "./presentation/auth/AuthContext";
import App from "./presentation/app/App";
import "./index.css";

const services = createDefaultAppServices();

ReactDOM.createRoot(document.getElementById("root")!).render(
  <React.StrictMode>
    <AppServicesProvider services={services}>
      <BrowserRouter>
        <AuthProvider>
          <App />
        </AuthProvider>
      </BrowserRouter>
    </AppServicesProvider>
  </React.StrictMode>
);
