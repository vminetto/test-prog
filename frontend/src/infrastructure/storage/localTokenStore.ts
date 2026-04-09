import type { TokenStore } from "../../application/ports/TokenStore";

const KEY = "rs_token";

export function createLocalTokenStore(): TokenStore {
  return {
    get() {
      return localStorage.getItem(KEY);
    },
    set(token) {
      if (token) localStorage.setItem(KEY, token);
      else localStorage.removeItem(KEY);
    },
  };
}
