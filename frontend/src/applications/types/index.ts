import type { Job } from '../../jobs/types';

export interface Application {
  id: number;
  job_id: number;
  applicant_id: number;
  status: 'pending' | 'reviewed' | 'rejected';
  created_at: string;
  job: Job;
}
