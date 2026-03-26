import { useState, useEffect } from 'react';
import { jobsService } from '../services/jobs.service';
import { useToast } from '../../shared/contexts/ToastContext';
import type { Job } from '../types';

export function useJobs() {
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(true);
  const toast = useToast();

  useEffect(() => {
    jobsService.getJobs()
      .then(setJobs)
      .catch((err: any) => toast.error(err.response?.data?.error ?? 'Erro ao carregar vagas.'))
      .finally(() => setLoading(false));
  }, [toast]);

  return { jobs, loading };
}
