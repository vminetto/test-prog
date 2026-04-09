/** Port: armazenamento do token de sessão (localStorage, memória em testes, etc.). */
export interface TokenStore {
  get(): string | null;
  set(token: string | null): void;
}
