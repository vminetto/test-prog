import { useState } from 'react';
import { applicationsService } from '../services/applications.service';
import { useToast } from '../../shared/contexts/ToastContext';

export function useApplications() {
  const [loading, setLoading] = useState(false);
  const toast = useToast();

  async function applyForJob(jobId: string | number): Promise<boolean> {
    setLoading(true);
    try {
      await applicationsService.applyForJob(jobId);
      toast.success('Candidatura enviada com sucesso!');
      return true;
    } catch (err: any) {
      const status = err.response?.status;
      if (status === 403) {
        toast.error('Você não pode se candidatar à sua própria vaga.');
      } else if (status === 409) {
        toast.error('Você já se candidatou a essa vaga.');
      } else if (status === 404) {
        toast.error('Vaga não encontrada.');
      } else {
        toast.error(err.response?.data?.error ?? 'Erro ao enviar candidatura.');
      }
      return false;
    } finally {
      setLoading(false);
    }
  }

  return { loading, applyForJob };
}
