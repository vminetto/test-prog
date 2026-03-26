import { createContext, useState } from 'react';
import type { ReactNode } from 'react';
import type { AuthContextData, User } from '../types/auth.types';

export const AuthContext = createContext<AuthContextData>({} as AuthContextData);

function loadUser(): User | null {
  const token = localStorage.getItem('@Recruit:token');
  const raw = localStorage.getItem('@Recruit:user');
  if (!token || !raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    localStorage.removeItem('@Recruit:token');
    localStorage.removeItem('@Recruit:user');
    return null;
  }
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<User | null>(loadUser);

  function login(token: string, loggedUser: User) {
    localStorage.setItem('@Recruit:token', token);
    localStorage.setItem('@Recruit:user', JSON.stringify(loggedUser));
    setUser(loggedUser);
  }

  function logout() {
    localStorage.removeItem('@Recruit:token');
    localStorage.removeItem('@Recruit:user');
    setUser(null);
    window.location.href = '/auth/login';
  }

  return (
    <AuthContext.Provider value={{ user, isAuthenticated: !!user, login, logout }}>
      {children}
    </AuthContext.Provider>
  );
}
