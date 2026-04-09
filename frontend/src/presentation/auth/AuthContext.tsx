import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
  type ReactNode,
} from "react";
import { useAppServices } from "../../app/AppServicesContext";
import type { User } from "../../domain/entities";

type AuthState = {
  user: User | null;
  ready: boolean;
  login: (email: string, password: string) => Promise<void>;
  register: (email: string, password: string) => Promise<void>;
  logout: () => void;
};

const AuthContext = createContext<AuthState | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const { authUseCases } = useAppServices();
  const [user, setUser] = useState<User | null>(null);
  const [ready, setReady] = useState(false);

  const logout = useCallback(() => {
    authUseCases.logout();
    setUser(null);
  }, [authUseCases]);

  const bootstrap = useCallback(async () => {
    const u = await authUseCases.bootstrap();
    setUser(u);
    setReady(true);
  }, [authUseCases]);

  useEffect(() => {
    void bootstrap();
  }, [bootstrap]);

  const login = useCallback(
    async (email: string, password: string) => {
      const u = await authUseCases.login(email, password);
      setUser(u);
    },
    [authUseCases]
  );

  const register = useCallback(
    async (email: string, password: string) => {
      const u = await authUseCases.register(email, password);
      setUser(u);
    },
    [authUseCases]
  );

  const value = useMemo(
    () => ({ user, ready, login, register, logout }),
    [user, ready, login, register, logout]
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth fora de AuthProvider");
  return ctx;
}
