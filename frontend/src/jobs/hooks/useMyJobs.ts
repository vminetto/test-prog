import { useEffect, useState } from 'react';
import { jobsService } from '../services/jobs.service';
import { useToast } from '../../shared/contexts/ToastContext';
import type { Job } from '../types';

export function useMyJobs() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const toast = useToast();

  useEffect(() => {
    jobsService.getMyJobs()
      .then(setJobs)
      .catch((err: any) => toast.error(err.response?.data?.error ?? 'Erro ao carregar suas vagas.'))
      .finally(() => setLoading(false));
  }, [toast]);

  return { jobs, loading };
}
