export interface LoginCredentials {
  email: string;
  password: string;
}

export interface RegisterCredentials {
  email: string;
  password: string;
}

import type { User } from '../../shared/types/auth.types';

export interface AuthResponse {
  token: string;
  user: User;
}
