import { useState, useEffect, FormEvent } from 'react';
import { AxiosError } from 'axios';
import { useAuth } from '../../contexts/AuthContext';
import api from '../../api/axios';
import { Job, Application } from '../../types';
import { toast } from '../../components/Toast';
import styles from '../Dashboard.module.css';

type Tab = 'my-jobs' | 'applicants';

const statusLabel: Record<string, string> = {
  pending: 'Pendente',
  reviewed: 'Em análise',
  accepted: 'Aceito',
  rejected: 'Rejeitado',
};
const statusColors: Record<string, { bg: string; color: string }> = {
  pending:  { bg: '#fef3c7', color: '#92400e' },
  reviewed: { bg: '#dbeafe', color: '#1e40af' },
  accepted: { bg: '#d1fae5', color: '#065f46' },
  rejected: { bg: '#fee2e2', color: '#991b1b' },
};

export default function CompanyDashboard() {
  const { user, logout } = useAuth();
  const [tab, setTab] = useState<Tab>('my-jobs');

  // Vagas
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loadingJobs, setLoadingJobs] = useState(false);
  const [showJobForm, setShowJobForm] = useState(false);
  const [editingJob, setEditingJob] = useState<Job | null>(null);
  const [jobForm, setJobForm] = useState({ title: '', description: '', company: '', location: '', salary: '' });
  const [jobFormLoading, setJobFormLoading] = useState(false);

  // Candidaturas
  const [selectedJobId, setSelectedJobId] = useState<number | null>(null);
  const [applications, setApplications] = useState<Application[]>([]);
  const [loadingApps, setLoadingApps] = useState(false);

  useEffect(() => { fetchJobs(); }, []);
  useEffect(() => {
    if (tab === 'applicants' && jobs.length > 0 && !selectedJobId) {
      setSelectedJobId(jobs[0].id);
    }
  }, [tab, jobs]);
  useEffect(() => {
    if (selectedJobId) fetchApplications(selectedJobId);
  }, [selectedJobId]);

  const fetchJobs = async () => {
    setLoadingJobs(true);
    try {
      const res = await api.get<Job[]>('/my-jobs');
      setJobs(res.data);
    } catch {
      toast('Erro ao buscar vagas', 'error');
    } finally {
      setLoadingJobs(false);
    }
  };

  const fetchApplications = async (jobId: number) => {
    setLoadingApps(true);
    try {
      const res = await api.get<Application[]>(`/jobs/${jobId}/applications`);
      setApplications(res.data);
    } catch {
      toast('Erro ao buscar candidaturas', 'error');
    } finally {
      setLoadingApps(false);
    }
  };

  const handleJobSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setJobFormLoading(true);
    try {
      if (editingJob) {
        await api.put(`/jobs/${editingJob.id}`, jobForm);
        toast('Vaga atualizada com sucesso', 'success');
      } else {
        await api.post('/jobs', jobForm);
        toast('Vaga criada com sucesso', 'success');
      }
      setShowJobForm(false);
      setEditingJob(null);
      setJobForm({ title: '', description: '', company: user?.company_name || '', location: '', salary: '' });
      fetchJobs();
    } catch (err) {
      const axiosErr = err as AxiosError<{ error: string }>;
      toast(axiosErr.response?.data?.error || 'Erro ao salvar vaga', 'error');
    } finally {
      setJobFormLoading(false);
    }
  };

  const openEdit = (job: Job) => {
    setEditingJob(job);
    setJobForm({ title: job.title, description: job.description, company: job.company, location: job.location || '', salary: job.salary || '' });
    setShowJobForm(true);
  };

  const handleDelete = async (id: number) => {
    if (!window.confirm('Excluir esta vaga?')) return;
    try {
      await api.delete(`/jobs/${id}`);
      toast('Vaga removida', 'success');
      fetchJobs();
    } catch {
      toast('Erro ao excluir vaga', 'error');
    }
  };

  const handleStatusChange = async (appId: number, status: string) => {
    try {
      await api.patch(`/applications/${appId}/status`, { status });
      toast('Status atualizado', 'success');
      if (selectedJobId) fetchApplications(selectedJobId);
    } catch {
      toast('Erro ao atualizar status', 'error');
    }
  };

  return (
    <div className={styles.layout}>
      <header className={styles.header}>
        <div className={styles.headerContent}>
          <div className={styles.logo}>
            <span className={styles.logoIcon}>💼</span>
            <span className={styles.logoText}>{user?.company_name || 'Recrutamento & Seleção'}</span>
          </div>
          <div className={styles.headerRight}>
            <span style={{ fontSize: 13, background: '#dbeafe', color: '#1e40af', padding: '3px 10px', borderRadius: 20, fontWeight: 600 }}>Empresa</span>
            <span className={styles.userEmail}>{user?.email}</span>
            <button onClick={logout} className={styles.logoutBtn}>Sair</button>
          </div>
        </div>
      </header>

      <nav style={{ background: 'white', borderBottom: '1px solid #e0e0e0', padding: '0 24px' }}>
        <div style={{ maxWidth: 1200, margin: '0 auto', display: 'flex' }}>
          {([['my-jobs', 'Minhas Vagas'], ['applicants', 'Candidatos']] as [Tab, string][]).map(([t, label]) => (
            <button
              key={t}
              className={`${styles.tab} ${tab === t ? styles.tabActive : ''}`}
              onClick={() => setTab(t)}
            >
              {t === 'my-jobs' ? '📋' : '👥'} {label}
            </button>
          ))}
        </div>
      </nav>

      <main className={styles.main}>
        {/* ── Minhas Vagas ── */}
        {tab === 'my-jobs' && (
          <div>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Minhas Vagas</h2>
              <button
                className={styles.primaryBtn}
                onClick={() => {
                  setEditingJob(null);
                  setJobForm({ title: '', description: '', company: user?.company_name || '', location: '', salary: '' });
                  setShowJobForm(true);
                }}
              >
                + Nova Vaga
              </button>
            </div>

            {loadingJobs ? (
              <p className={styles.emptyMsg}>Carregando...</p>
            ) : jobs.length === 0 ? (
              <p className={styles.emptyMsg}>Você ainda não cadastrou nenhuma vaga.</p>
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
                    <div className={styles.cardActions}>
                      <button
                        className={styles.editBtn}
                        onClick={() => { setSelectedJobId(job.id); setTab('applicants'); }}
                      >
                        Ver Candidatos
                      </button>
                      <button className={styles.editBtn} onClick={() => openEdit(job)}>Editar</button>
                      <button className={styles.deleteBtn} onClick={() => handleDelete(job.id)}>Excluir</button>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* ── Candidatos ── */}
        {tab === 'applicants' && (
          <div>
            <div className={styles.sectionHeader}>
              <h2 className={styles.sectionTitle}>Candidatos</h2>
              {jobs.length > 0 && (
                <select
                  className={styles.searchInput}
                  value={selectedJobId ?? ''}
                  onChange={(e) => setSelectedJobId(Number(e.target.value))}
                  style={{ cursor: 'pointer' }}
                >
                  {jobs.map((j) => (
                    <option key={j.id} value={j.id}>{j.title}</option>
                  ))}
                </select>
              )}
            </div>

            {loadingApps ? (
              <p className={styles.emptyMsg}>Carregando candidaturas...</p>
            ) : applications.length === 0 ? (
              <p className={styles.emptyMsg}>Nenhuma candidatura para esta vaga.</p>
            ) : (
              <div style={{ display: 'flex', flexDirection: 'column', gap: 16 }}>
                {applications.map((app) => (
                  <div key={app.id} style={{ background: 'white', borderRadius: 12, padding: 20, boxShadow: '0 1px 4px rgba(0,0,0,0.08)', border: '1px solid #eee' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start', flexWrap: 'wrap', gap: 12 }}>
                      {/* Dados do candidato */}
                      <div>
                        <p style={{ fontWeight: 700, fontSize: 16, color: '#1a1a2e', marginBottom: 6 }}>
                          {app.user?.name || 'Sem nome'}
                        </p>
                        <div style={{ display: 'flex', flexDirection: 'column', gap: 4 }}>
                          <span style={{ fontSize: 14, color: '#4f46e5' }}>✉ {app.user?.email}</span>
                          {app.user?.phone && <span style={{ fontSize: 14, color: '#555' }}>📞 {app.user.phone}</span>}
                          {app.user?.linkedin && (
                            <span style={{ fontSize: 14, color: '#0077b5' }}>
                              🔗 <a href={app.user.linkedin.startsWith('http') ? app.user.linkedin : `https://${app.user.linkedin}`} target="_blank" rel="noreferrer" style={{ color: 'inherit' }}>
                                {app.user.linkedin}
                              </a>
                            </span>
                          )}
                        </div>
                      </div>

                      {/* Status */}
                      <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-end', gap: 8 }}>
                        <select
                          value={app.status}
                          onChange={(e) => handleStatusChange(app.id, e.target.value)}
                          style={{
                            ...statusColors[app.status],
                            border: 'none',
                            padding: '4px 12px',
                            borderRadius: 20,
                            fontWeight: 600,
                            fontSize: 13,
                            cursor: 'pointer',
                            outline: 'none',
                          }}
                        >
                          {Object.entries(statusLabel).map(([k, v]) => (
                            <option key={k} value={k}>{v}</option>
                          ))}
                        </select>
                        <span style={{ fontSize: 12, color: '#aaa' }}>
                          {new Date(app.created_at).toLocaleDateString('pt-BR')}
                        </span>
                      </div>
                    </div>

                    {app.message && (
                      <div style={{ marginTop: 12, padding: '10px 14px', background: '#f8f9fa', borderRadius: 8, fontSize: 14, color: '#555', fontStyle: 'italic' }}>
                        💬 {app.message}
                      </div>
                    )}
                  </div>
                ))}
              </div>
            )}
          </div>
        )}
      </main>

      {/* Modal vaga */}
      {showJobForm && (
        <div className={styles.overlay} onClick={() => setShowJobForm(false)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>{editingJob ? 'Editar Vaga' : 'Nova Vaga'}</h2>
            <form onSubmit={handleJobSubmit} className={styles.modalForm}>
              <div className={styles.field}>
                <label className={styles.label}>Título *</label>
                <input type="text" required className={styles.input} value={jobForm.title} onChange={(e) => setJobForm({ ...jobForm, title: e.target.value })} placeholder="Ex: Desenvolvedor Full Stack" />
              </div>
              <div className={styles.field}>
                <label className={styles.label}>Empresa *</label>
                <input type="text" required className={styles.input} value={jobForm.company} onChange={(e) => setJobForm({ ...jobForm, company: e.target.value })} />
              </div>
              <div className={styles.field}>
                <label className={styles.label}>Descrição *</label>
                <textarea required className={styles.textarea} rows={4} value={jobForm.description} onChange={(e) => setJobForm({ ...jobForm, description: e.target.value })} placeholder="Requisitos e responsabilidades..." />
              </div>
              <div className={styles.row}>
                <div className={styles.field}>
                  <label className={styles.label}>Localização</label>
                  <input type="text" className={styles.input} value={jobForm.location} onChange={(e) => setJobForm({ ...jobForm, location: e.target.value })} placeholder="São Paulo, SP / Remoto" />
                </div>
                <div className={styles.field}>
                  <label className={styles.label}>Salário</label>
                  <input type="text" className={styles.input} value={jobForm.salary} onChange={(e) => setJobForm({ ...jobForm, salary: e.target.value })} placeholder="R$ 5.000 - 8.000" />
                </div>
              </div>
              <div className={styles.modalActions}>
                <button type="button" className={styles.cancelBtn} onClick={() => setShowJobForm(false)}>Cancelar</button>
                <button type="submit" className={styles.primaryBtn} disabled={jobFormLoading}>
                  {jobFormLoading ? 'Salvando...' : editingJob ? 'Salvar Alterações' : 'Criar Vaga'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
