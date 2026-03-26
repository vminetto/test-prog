export interface User {
  id: string;
  email: string;
  name?: string;
}

export interface AuthContextData {
  user: User | null;
  isAuthenticated: boolean;
  login: (token: string, user: User) => void;
  logout: () => void;
}
