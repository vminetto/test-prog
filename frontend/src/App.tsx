import { Routes, Route, Navigate } from 'react-router';
import { PublicRoute } from './shared/routes/PublicRoute';
import { ProtectedRoute } from './shared/routes/ProtectedRoute';
import { MainLayout } from './shared/layout/MainLayout';
import { AuthRoutes } from './auth/routes';
import { JobsRoutes } from './jobs/routes';
import { ApplicationsRoutes } from './applications/routes';
import { NotFoundPage } from './shared/pages/NotFoundPage';

function App() {
  return (
    <Routes>
      <Route path="/" element={<Navigate to="/dashboard/vagas" replace />} />

      <Route path="/auth/*" element={<PublicRoute />}>
        <Route path="*" element={<AuthRoutes />} />
      </Route>

      <Route path="/dashboard" element={<Navigate to="/dashboard/vagas" replace />} />

      <Route path="/dashboard/*" element={<ProtectedRoute />}>
        <Route element={<MainLayout />}>
          <Route path="vagas/*" element={<JobsRoutes />} />
          <Route path="candidaturas/*" element={<ApplicationsRoutes />} />
        </Route>
      </Route>

      <Route path="*" element={<NotFoundPage />} />
    </Routes>
  );
}

export default App;
