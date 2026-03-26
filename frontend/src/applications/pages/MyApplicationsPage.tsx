import { useMyApplications } from '../hooks/useMyApplications';
import {
  Container,
  Header,
  Title,
  ApplicationsList,
  ApplicationCard,
  JobInfo,
  JobTitle,
  JobCompany,
  StatusBadge,
  EmptyState,
} from '../styles/Applications.styles';

const statusLabel: Record<string, string> = {
  pending: 'Pendente',
  reviewed: 'Em análise',
  rejected: 'Rejeitado',
};

export function MyApplicationsPage() {
  const { applications, loading } = useMyApplications();

  return (
    <Container>
      <Header>
        <Title>Minhas candidaturas</Title>
      </Header>

      {loading && <EmptyState>Carregando candidaturas...</EmptyState>}

      {!loading && (
        applications.length > 0 ? (
          <ApplicationsList>
            {applications.map(app => (
              <ApplicationCard key={app.id}>
                <JobInfo>
                  <JobTitle>{app.job?.title ?? 'Vaga não encontrada'}</JobTitle>
                  <JobCompany>{app.job?.company ?? ''}</JobCompany>
                </JobInfo>
                <StatusBadge status={app.status}>
                  {statusLabel[app.status] ?? app.status}
                </StatusBadge>
              </ApplicationCard>
            ))}
          </ApplicationsList>
        ) : (
          <EmptyState>Você ainda não se candidatou a nenhuma vaga.</EmptyState>
        )
      )}
    </Container>
  );
}
