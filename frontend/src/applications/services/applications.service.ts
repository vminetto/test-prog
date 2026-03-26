import { api } from '../../shared/api';
import type { Application } from '../types';

export const applicationsService = {
  getMyApplications: async (): Promise<Application[]> => {
    const response = await api.get<Application[]>('/applications/mine');
    return response.data;
  },

  applyForJob: async (jobId: string | number): Promise<Application> => {
    const response = await api.post<Application>(`/jobs/${jobId}/apply`, {});
    return response.data;
  },
};
