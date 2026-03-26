import { Navigate, Outlet } from 'react-router';
import { useAuth } from '../hooks/useAuth';

export const PublicRoute = () => {
  const { isAuthenticated } = useAuth();

  return isAuthenticated ? <Navigate to="/dashboard/vagas" replace /> : <Outlet />;
};
