import { useEffect, useState } from 'react';
import { applicationsService } from '../services/applications.service';
import { useToast } from '../../shared/contexts/ToastContext';
import type { Application } from '../types';

export function useMyApplications() {
  const [applications, setApplications] = useState<Application[]>([]);
  const [loading, setLoading] = useState(true);
  const toast = useToast();

  useEffect(() => {
    applicationsService.getMyApplications()
      .then(setApplications)
      .catch((err: any) => toast.error(err.response?.data?.error ?? 'Erro ao carregar candidaturas.'))
      .finally(() => setLoading(false));
  }, [toast]);

  return { applications, loading };
}
