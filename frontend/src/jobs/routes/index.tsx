import { Route, Routes } from 'react-router';
import { JobsPage } from '../pages/JobsPage';
import { CreateJobPage } from '../pages/CreateJobPage';
import { MyJobsPage } from '../pages/MyJobsPage';

export const JobsRoutes = () => {
  return (
    <Routes>
      <Route index element={<JobsPage />} />
      <Route path="publicar" element={<CreateJobPage />} />
      <Route path="minhas-vagas" element={<MyJobsPage />} />
    </Routes>
  );
};
