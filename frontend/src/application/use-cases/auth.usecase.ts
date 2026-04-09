import type { AuthGateway } from "../ports/AuthGateway";
import type { TokenStore } from "../ports/TokenStore";
import type { User } from "../../domain/entities";

export type AuthUseCases = {
  bootstrap(): Promise<User | null>;
  login(email: string, password: string): Promise<User>;
  register(email: string, password: string): Promise<User>;
  logout(): void;
};

export function createAuthUseCases(
  gateway: AuthGateway,
  tokenStore: TokenStore
): AuthUseCases {
  return {
    async bootstrap() {
      if (!tokenStore.get()) return null;
      try {
        return await gateway.me();
      } catch {
        tokenStore.set(null);
        return null;
      }
    },

    async login(email, password) {
      const { token, user } = await gateway.login(email, password);
      tokenStore.set(token);
      return user;
    },

    async register(email, password) {
      const { token, user } = await gateway.register(email, password);
      tokenStore.set(token);
      return user;
    },

    logout() {
      tokenStore.set(null);
    },
  };
}
