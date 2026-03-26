import { useState } from 'react';
import { useNavigate } from 'react-router';
import { authService } from '../services/auth.service';
import { useAuth } from '../../shared/hooks/useAuth';
import { useToast } from '../../shared/contexts/ToastContext';
import type { LoginCredentials, RegisterCredentials } from '../types';

export function useAuthFlow() {
  const [loading, setLoading] = useState(false);
  const { login } = useAuth();
  const navigate = useNavigate();
  const toast = useToast();

  async function handleLogin(credentials: LoginCredentials) {
    setLoading(true);
    try {
      const data = await authService.login(credentials);
      login(data.token, data.user);
      navigate('/dashboard/vagas');
    } catch (err: any) {
      toast.error(err.response?.data?.error ?? 'E-mail ou senha inválidos.');
    } finally {
      setLoading(false);
    }
  }

  async function handleRegister(credentials: RegisterCredentials) {
    setLoading(true);
    try {
      const data = await authService.register(credentials);
      login(data.token, data.user);
      navigate('/dashboard/vagas');
    } catch (err: any) {
      toast.error(err.response?.data?.error ?? 'Erro ao criar conta. Tente novamente.');
    } finally {
      setLoading(false);
    }
  }

  return { handleLogin, handleRegister, loading };
}
