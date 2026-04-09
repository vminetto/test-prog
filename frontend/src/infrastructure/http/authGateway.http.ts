import type { AxiosInstance } from "axios";
import type { AuthGateway } from "../../application/ports/AuthGateway";
import type { User } from "../../domain/entities";

export function createAuthGatewayHttp(http: AxiosInstance): AuthGateway {
  return {
    async login(email, password) {
      const { data } = await http.post<{ token: string; user: User }>("/auth/login", {
        email,
        password,
      });
      return data;
    },
    async register(email, password) {
      const { data } = await http.post<{ token: string; user: User }>("/auth/register", {
        email,
        password,
      });
      return data;
    },
    async me() {
      const { data } = await http.get<User>("/me");
      return data;
    },
  };
}
