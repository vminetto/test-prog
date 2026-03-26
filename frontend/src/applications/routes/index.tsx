import { Route, Routes } from 'react-router';
import { MyApplicationsPage } from '../pages/MyApplicationsPage';

export const ApplicationsRoutes = () => {
  return (
    <Routes>
      <Route index element={<MyApplicationsPage />} />
    </Routes>
  );
};
