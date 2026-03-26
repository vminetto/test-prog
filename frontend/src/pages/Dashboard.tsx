import { useAuth } from '../contexts/AuthContext';
import AdminDashboard from './admin/Dashboard';
import CompanyDashboard from './company/Dashboard';
import ProfessionalDashboard from './professional/Dashboard';

export default function Dashboard() {
  const { user } = useAuth();

  if (user?.role === 'admin') return <AdminDashboard />;
  if (user?.role === 'company') return <CompanyDashboard />;
  return <ProfessionalDashboard />;
}
