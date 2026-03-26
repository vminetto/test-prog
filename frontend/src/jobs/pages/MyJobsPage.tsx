import { useMyJobs } from '../hooks/useMyJobs';
import {
  Container,
  Header,
  Title,
  JobsGrid,
  JobCard,
  JobTitle,
  JobCompany,
  JobDetailsRow,
  JobDetail,
  EmptyState,
} from '../styles/Jobs.styles';

export function MyJobsPage() {
  const { jobs, loading } = useMyJobs();

  return (
    <Container>
      <Header>
        <Title>Minhas vagas</Title>
      </Header>

      {loading && <EmptyState>Carregando vagas...</EmptyState>}

      {!loading && (
        jobs.length > 0 ? (
          <JobsGrid>
            {jobs.map(job => (
              <JobCard key={job.id}>
                <JobTitle>{job.title}</JobTitle>
                <JobCompany>{job.company}</JobCompany>
                <JobDetailsRow>
                  <JobDetail>{job.location}</JobDetail>
                  <JobDetail>R$ {Number(job.salary || 0).toLocaleString('pt-BR')}</JobDetail>
                </JobDetailsRow>
              </JobCard>
            ))}
          </JobsGrid>
        ) : (
          <EmptyState>Você ainda não publicou nenhuma vaga.</EmptyState>
        )
      )}
    </Container>
  );
}
