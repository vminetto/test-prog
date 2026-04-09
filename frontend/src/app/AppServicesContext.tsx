import { createContext, useContext, type ReactNode } from "react";
import type { AppServices } from "./createAppServices";

const AppServicesContext = createContext<AppServices | null>(null);

export function AppServicesProvider({
  children,
  services,
}: {
  children: ReactNode;
  services: AppServices;
}) {
  return <AppServicesContext.Provider value={services}>{children}</AppServicesContext.Provider>;
}

export function useAppServices(): AppServices {
  const ctx = useContext(AppServicesContext);
  if (!ctx) {
    throw new Error("useAppServices deve ser usado dentro de AppServicesProvider");
  }
  return ctx;
}
