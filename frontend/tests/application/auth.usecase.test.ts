import { describe, it, expect } from "vitest";
import { createAuthUseCases } from "../../src/application/use-cases/auth.usecase";
import type { AuthGateway } from "../../src/application/ports/AuthGateway";
import type { TokenStore } from "../../src/application/ports/TokenStore";

function memoryTokenStore(): TokenStore {
  let token: string | null = null;
  return {
    get: () => token,
    set: (t) => {
      token = t;
    },
  };
}

function stubAuthGateway(): AuthGateway {
  return {
    async login(email, password) {
      if (email === "a@b.c" && password === "segredo12") {
        return { token: "tok-1", user: { id: 1, email: "a@b.c" } };
      }
      throw Object.assign(new Error("unauthorized"), { response: { status: 401 } });
    },
    async register(email: string, password: string) {
      void password;
      return { token: "tok-2", user: { id: 2, email } };
    },
    async me() {
      return { id: 1, email: "a@b.c" };
    },
  };
}

describe("createAuthUseCases", () => {
  it("login persiste token e devolve usuário", async () => {
    const store = memoryTokenStore();
    const uc = createAuthUseCases(stubAuthGateway(), store);
    const user = await uc.login("a@b.c", "segredo12");
    expect(user.email).toBe("a@b.c");
    expect(store.get()).toBe("tok-1");
  });

  it("bootstrap sem token retorna null", async () => {
    const uc = createAuthUseCases(stubAuthGateway(), memoryTokenStore());
    const u = await uc.bootstrap();
    expect(u).toBeNull();
  });

  it("bootstrap com token chama me", async () => {
    const store = memoryTokenStore();
    store.set("any");
    const uc = createAuthUseCases(stubAuthGateway(), store);
    const u = await uc.bootstrap();
    expect(u?.email).toBe("a@b.c");
  });

  it("logout limpa token", () => {
    const store = memoryTokenStore();
    store.set("x");
    const uc = createAuthUseCases(stubAuthGateway(), store);
    uc.logout();
    expect(store.get()).toBeNull();
  });
});
