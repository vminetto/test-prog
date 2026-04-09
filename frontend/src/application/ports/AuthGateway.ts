import type { User } from "../../domain/entities";

/** Port: autenticação via API. */
export interface AuthGateway {
  login(email: string, password: string): Promise<{ token: string; user: User }>;
  register(email: string, password: string): Promise<{ token: string; user: User }>;
  me(): Promise<User>;
}
