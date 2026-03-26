import { useState } from 'react';
import { useNavigate } from 'react-router';
import { jobsService } from '../services/jobs.service';
import { useToast } from '../../shared/contexts/ToastContext';
import type { CreateJobDTO } from '../types';

export function useCreateJob() {
  const [loading, setLoading] = useState(false);
  const navigate = useNavigate();
  const toast = useToast();

  async function createJob(dto: CreateJobDTO) {
    setLoading(true);
    try {
      await jobsService.createJob(dto);
      toast.success('Vaga publicada com sucesso!');
      navigate('/dashboard/vagas');
    } catch (err: any) {
      toast.error(err.response?.data?.error ?? 'Erro ao publicar vaga.');
    } finally {
      setLoading(false);
    }
  }

  return { createJob, loading };
}
