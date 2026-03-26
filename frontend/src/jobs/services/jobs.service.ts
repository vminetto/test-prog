import { api } from '../../shared/api';
import type { Job, CreateJobDTO } from '../types';

export const jobsService = {
  getJobs: async (): Promise<Job[]> => {
    const response = await api.get<Job[]>('/jobs');
    return response.data;
  },

  getJobById: async (id: string): Promise<Job> => {
    const response = await api.get<Job>(`/jobs/${id}`);
    return response.data;
  },

  createJob: async (job: CreateJobDTO): Promise<Job> => {
    const response = await api.post<Job>('/jobs', job);
    return response.data;
  },

  getMyJobs: async (): Promise<Job[]> => {
    const response = await api.get<Job[]>('/jobs/mine');
    return response.data;
  },
};
