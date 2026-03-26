import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router';
import { useJobs } from '../hooks/useJobs';
import { useApplications } from '../../applications/hooks/useApplications';
import { useMyApplications } from '../../applications/hooks/useMyApplications';
import {
  Container,
  Header,
  Title,
  ActionButton,
  SearchBar,
  JobsGrid,
  JobCard,
  JobTitle,
  JobCompany,
  JobDetailsRow,
  JobDetail,
  EmptyState,
  ApplyButton,
} from '../styles/Jobs.styles';

export function JobsPage() {
  const { jobs, loading } = useJobs();
  const { applyForJob, loading: applying } = useApplications();
  const { applications, loading: applicationsLoading } = useMyApplications();
  const [applied, setApplied] = useState<Set<string>>(new Set());
  const [search, setSearch] = useState('');
  const navigate = useNavigate();

  useEffect(() => {
    if (!applicationsLoading) {
      setApplied(prev => new Set([
        ...prev,
        ...applications.map(a => String(a.job_id)),
      ]));
    }
  }, [applications, applicationsLoading]);

  async function handleApply(jobId: string | number) {
    const ok = await applyForJob(jobId);
    if (ok) setApplied(prev => new Set(prev).add(String(jobId)));
  }

  const filtered = jobs.filter(job => {
    const q = search.toLowerCase();
    return (
      job.title.toLowerCase().includes(q) ||
      job.company.toLowerCase().includes(q) ||
      job.location.toLowerCase().includes(q)
    );
  });

  return (
    <Container>
      <Header>
        <Title>Vagas disponíveis</Title>
        <ActionButton onClick={() => navigate('/dashboard/vagas/publicar')}>
          Publicar vaga
        </ActionButton>
      </Header>

      <SearchBar
        type="text"
        placeholder="Buscar por título, empresa ou localidade..."
        value={search}
        onChange={e => setSearch(e.target.value)}
      />

      {loading && <EmptyState>Carregando vagas...</EmptyState>}

      {!loading && (
        filtered.length > 0 ? (
          <JobsGrid>
            {filtered.map(job => (
              <JobCard key={job.id}>
                <JobTitle>{job.title}</JobTitle>
                <JobCompany>{job.company}</JobCompany>
                <JobDetailsRow>
                  <JobDetail>{job.location}</JobDetail>
                  <JobDetail>R$ {Number(job.salary || 0).toLocaleString('pt-BR')}</JobDetail>
                </JobDetailsRow>
                {job.status === 'open' ? (
                  <ApplyButton
                    onClick={() => handleApply(job.id)}
                    disabled={applying || applied.has(String(job.id))}
                  >
                    {applied.has(String(job.id)) ? 'Candidatura enviada' : 'Candidatar-se'}
                  </ApplyButton>
                ) : (
                  <ApplyButton disabled>Vaga encerrada</ApplyButton>
                )}
              </JobCard>
            ))}
          </JobsGrid>
        ) : (
          <EmptyState>
            {search ? 'Nenhuma vaga encontrada para essa busca.' : 'Nenhuma vaga disponível.'}
          </EmptyState>
        )
      )}
    </Container>
  );
}
