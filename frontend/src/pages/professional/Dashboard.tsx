import { useState, useEffect, FormEvent } from 'react';
import { AxiosError } from 'axios';
import { useAuth } from '../../contexts/AuthContext';
import api from '../../api/axios';
import { Job, Application } from '../../types';
import { toast } from '../../components/Toast';
import styles from '../Dashboard.module.css';

type Tab = 'jobs' | 'my-applications';

const statusLabel: Record<string, string> = {
  pending: 'Pendente',
  reviewed: 'Em análise',
  accepted: 'Aceito',
  rejected: 'Rejeitado',
};
const statusClass: Record<string, string> = {
  pending:  styles.statusPending,
  reviewed: styles.statusReviewed,
  accepted: styles.statusAccepted,
  rejected: styles.statusRejected,
};

export default function ProfessionalDashboard() {
  const { user, logout } = useAuth();
  const [tab, setTab] = useState<Tab>('jobs');

  // Busca de vagas
  const [jobs, setJobs] = useState<Job[]>([]);
  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [loadingJobs, setLoadingJobs] = useState(false);

  // Candidaturas
  const [applications, setApplications] = useState<Application[]>([]);
  const [loadingApps, setLoadingApps] = useState(false);

  // Modal candidatura
  const [applyingJob, setApplyingJob] = useState<Job | null>(null);
  const [applyMessage, setApplyMessage] = useState('');
  const [applyLoading, setApplyLoading] = useState(false);

  // Modal editar candidatura
  const [editingApp, setEditingApp] = useState<Application | null>(null);
  const [editMessage, setEditMessage] = useState('');
  const [editLoading, setEditLoading] = useState(false);

  useEffect(() => {
    if (tab === 'jobs') fetchJobs();
    if (tab === 'my-applications') fetchApplications();
  }, [tab]);

  useEffect(() => {
    const t = setTimeout(() => setSearch(searchInput), 400);
    return () => clearTimeout(t);
  }, [searchInput]);

  useEffect(() => {
    if (tab === 'jobs') fetchJobs();
  }, [search]);

  const fetchJobs = async () => {
    setLoadingJobs(true);
    try {
      const res = await api.get<Job[]>(`/jobs${search ? `?search=${encodeURIComponent(search)}` : ''}`);
      setJobs(res.data);
    } catch {
      toast('Erro ao buscar vagas', 'error');
    } finally {
      setLoadingJobs(false);
    }
  };

  const fetchApplications = async () => {
    setLoadingApps(true);
    try {
      const res = await api.get<Application[]>('/my-applications');
      setApplications(res.data);
    } catch {
      toast('Erro ao buscar candidaturas', 'error');
    } finally {
      setLoadingApps(false);
    }
  };

  const handleApply = async (e: FormEvent) => {
    e.preventDefault();
    if (!applyingJob) return;
    setApplyLoading(true);
    try {
      await api.post(`/jobs/${applyingJob.id}/apply`, { message: applyMessage });
      toast('Candidatura enviada com sucesso!', 'success');
      setApplyingJob(null);
      setApplyMessage('');
    } catch (err) {
      const axiosErr = err as AxiosError<{ error: string }>;
      toast(axiosErr.response?.data?.error || 'Erro ao se candidatar', 'error');
    } finally {
      setApplyLoading(false);
    }
  };

  const openEditApp = (app: Application) => {
    setEditingApp(app);
    setEditMessage(app.message);
  };

  const handleEditApp = async (e: FormEvent) => {
    e.preventDefault();
    if (!editingApp) return;
    setEditLoading(true);
    try {
      await api.put(`/my-applications/${editingApp.id}`, { message: editMessage });
      toast('Candidatura atualizada', 'success');
      setEditingApp(null);
      fetchApplications();
    } catch (err) {
      const axiosErr = err as AxiosError<{ error: string }>;
      toast(axiosErr.response?.data?.error || 'Erro ao atualizar', 'error');
    } finally {
      setEditLoading(false);
    }
  };

  const handleCancelApp = async (id: number) => {
    if (!window.confirm('Cancelar candidatura?')) return;
    try {
      await api.delete(`/my-applications/${id}`);
      toast('Candidatura cancelada', 'success');
      fetchApplications();
    } catch {
      toast('Erro ao cancelar candidatura', 'error');
    }
  };

  const appliedJobIds = new Set(applications.map((a) => a.job_id));

  return (
    <div className={styles.layout}>
      <header className={styles.header}>
        <div className={styles.headerContent}>
          <div className={styles.logo}>
            <span className={styles.logoIcon}>💼</span>
            <span className={styles.logoText}>Recrutamento & Seleção</span>
          </div>
          <div className={styles.headerRight}>
            <span style={{ fontSize: 13, background: '#d1fae5', color: '#065f46', padding: '3px 10px', borderRadius: 20, fontWeight: 600 }}>Profissional</span>
            <span className={styles.userEmail}>{user?.name || user?.email}</span>
            <button onClick={logout} className={styles.logoutBtn}>Sair</button>
          </div>
        </div>
      </header>

      <nav style={{ background: 'white', borderBottom: '1px solid #e0e0e0', padding: '0 24px' }}>
        <div style={{ maxWidth: 1200, margin: '0 auto', display: 'flex' }}>
          {([['jobs', '🔍 Buscar Vagas'], ['my-applications', '📩 Minhas Candidaturas']] as [Tab, string][]).map(([t, label]) => (
            <button
              key={t}
              className={`${styles.tab} ${tab === t ? styles.tabActive : ''}`}
              onClick={() => setTab(t)}
            >
              {label}
            </button>
          ))}
        </div>
      </nav>

      <main className={styles.main}>
        {/* ── Buscar Vagas ── */}
        {tab === 'jobs' && (
          <div>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Vagas Disponíveis</h2>
              <input
                type="text"
                placeholder="Buscar por título, empresa, localização..."
                value={searchInput}
                onChange={(e) => setSearchInput(e.target.value)}
                className={styles.searchInput}
              />
            </div>

            {loadingJobs ? (
              <p className={styles.emptyMsg}>Carregando vagas...</p>
            ) : jobs.length === 0 ? (
              <p className={styles.emptyMsg}>Nenhuma vaga encontrada.</p>
            ) : (
              <div className={styles.grid}>
                {jobs.map((job) => (
                  <div key={job.id} className={styles.card}>
                    <div className={styles.cardHeader}>
                      <h3 className={styles.jobTitle}>{job.title}</h3>
                      <span className={styles.company}>{job.company}</span>
                    </div>
                    <p className={styles.description}>{job.description}</p>
                    <div className={styles.meta}>
                      {job.location && <span>📍 {job.location}</span>}
                      {job.salary && <span>💰 {job.salary}</span>}
                    </div>
                    <div className={styles.cardFooter}>
                      <span className={styles.postedBy}>por {job.user?.company_name || job.user?.email}</span>
                      {appliedJobIds.has(job.id) ? (
                        <span style={{ fontSize: 13, color: '#10b981', fontWeight: 600 }}>✓ Candidatado</span>
                      ) : (
                        <button
                          className={styles.applyBtn}
                          onClick={() => { setApplyingJob(job); setApplyMessage(''); }}
                        >
                          Candidatar-se
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* ── Minhas Candidaturas ── */}
        {tab === 'my-applications' && (
          <div>
            <h2 className={styles.sectionTitle} style={{ marginBottom: 24 }}>Minhas Candidaturas</h2>
            {loadingApps ? (
              <p className={styles.emptyMsg}>Carregando...</p>
            ) : applications.length === 0 ? (
              <p className={styles.emptyMsg}>Você ainda não se candidatou a nenhuma vaga.</p>
            ) : (
              <div className={styles.grid}>
                {applications.map((app) => (
                  <div key={app.id} className={styles.card}>
                    <div className={styles.cardHeader}>
                      <h3 className={styles.jobTitle}>{app.job?.title}</h3>
                      <span className={`${styles.status} ${statusClass[app.status]}`}>
                        {statusLabel[app.status]}
                      </span>
                    </div>
                    <span className={styles.company}>{app.job?.company}</span>
                    <div className={styles.meta}>
                      {app.job?.location && <span>📍 {app.job.location}</span>}
                      {app.job?.salary && <span>💰 {app.job.salary}</span>}
                    </div>
                    {app.message && (
                      <p className={styles.message}>💬 {app.message}</p>
                    )}
                    <p className={styles.date}>
                      Candidatura em {new Date(app.created_at).toLocaleDateString('pt-BR')}
                    </p>
                    <div className={styles.cardActions}>
                      <button className={styles.editBtn} onClick={() => openEditApp(app)}>
                        Editar mensagem
                      </button>
                      <button className={styles.deleteBtn} onClick={() => handleCancelApp(app.id)}>
                        Cancelar
                      </button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </main>

      {/* Modal candidatura */}
      {applyingJob && (
        <div className={styles.overlay} onClick={() => setApplyingJob(null)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Candidatar-se</h2>
            <p className={styles.applyJobInfo}>
              <strong>{applyingJob.title}</strong> — {applyingJob.company}
            </p>
            <form onSubmit={handleApply} className={styles.modalForm}>
              <div className={styles.field}>
                <label className={styles.label}>Mensagem (opcional)</label>
                <textarea
                  value={applyMessage}
                  onChange={(e) => setApplyMessage(e.target.value)}
                  className={styles.textarea}
                  rows={4}
                  placeholder="Apresente-se ou deixe uma mensagem para o recrutador..."
                />
              </div>
              <div className={styles.modalActions}>
                <button type="button" className={styles.cancelBtn} onClick={() => setApplyingJob(null)}>Cancelar</button>
                <button type="submit" className={styles.primaryBtn} disabled={applyLoading}>
                  {applyLoading ? 'Enviando...' : 'Enviar Candidatura'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Modal editar candidatura */}
      {editingApp && (
        <div className={styles.overlay} onClick={() => setEditingApp(null)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Editar Candidatura</h2>
            <p className={styles.applyJobInfo}>
              <strong>{editingApp.job?.title}</strong> — {editingApp.job?.company}
            </p>
            <form onSubmit={handleEditApp} className={styles.modalForm}>
              <div className={styles.field}>
                <label className={styles.label}>Mensagem</label>
                <textarea
                  value={editMessage}
                  onChange={(e) => setEditMessage(e.target.value)}
                  className={styles.textarea}
                  rows={4}
                />
              </div>
              <div className={styles.modalActions}>
                <button type="button" className={styles.cancelBtn} onClick={() => setEditingApp(null)}>Cancelar</button>
                <button type="submit" className={styles.primaryBtn} disabled={editLoading}>
                  {editLoading ? 'Salvando...' : 'Salvar'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
