import { useState, useEffect } from 'react';
import type { FormEvent } from 'react';
import { Link } from 'react-router-dom';
import api from '../api/axios';
import { useAuth } from '../context/AuthContext';

interface Job {
  id: number;
  title: string;
  description: string;
  created_at: string;
}

export default function JobSearch() {
  const { logout } = useAuth();
  const [query, setQuery] = useState('');
  const [jobs, setJobs] = useState<Job[]>([]);
  const [loading, setLoading] = useState(false);
  const [applyingId, setApplyingId] = useState<number | null>(null);
  const [messages, setMessages] = useState<Record<number, string>>({});

  function fetchJobs(search = '') {
    setLoading(true);
    api.get('/jobs', { params: { search } })
      .then((r) => setJobs(r.data || []))
      .finally(() => setLoading(false));
  }

  useEffect(() => { fetchJobs(); }, []);

  function handleSearch(e: FormEvent) {
    e.preventDefault();
    fetchJobs(query);
  }

  async function handleApply(jobId: number) {
    setApplyingId(jobId);
    try {
      await api.post('/applications', { job_id: jobId });
      setMessages((prev) => ({ ...prev, [jobId]: 'Candidatura realizada!' }));
    } catch {
      setMessages((prev) => ({ ...prev, [jobId]: 'Erro ao candidatar (já candidatado?).' }));
    } finally {
      setApplyingId(null);
    }
  }

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>Buscar Vagas</h1>
        <nav className="header-nav">
          <Link to="/" className="btn-secondary">Início</Link>
          <Link to="/jobs/new" className="btn-secondary">Publicar Vaga</Link>
          <button onClick={logout} className="btn-outline">Sair</button>
        </nav>
      </header>

      <main className="main-content">
        <form onSubmit={handleSearch} className="search-form">
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar por título ou descrição..."
            className="search-input"
          />
          <button type="submit" className="btn-primary">Buscar</button>
        </form>

        {loading && <p className="loading">Carregando...</p>}

        <div className="list">
          {!loading && jobs.length === 0 && (
            <p className="empty">Nenhuma vaga encontrada.</p>
          )}
          {jobs.map((job) => (
            <div key={job.id} className="card">
              <h3>{job.title}</h3>
              <p>{job.description}</p>
              <div className="card-footer">
                <span className="date">{new Date(job.created_at).toLocaleDateString('pt-BR')}</span>
                {messages[job.id] ? (
                  <span className={messages[job.id].includes('realizada') ? 'success' : 'error'}>
                    {messages[job.id]}
                  </span>
                ) : (
                  <button
                    className="btn-primary"
                    onClick={() => handleApply(job.id)}
                    disabled={applyingId === job.id}
                  >
                    {applyingId === job.id ? 'Candidatando...' : 'Candidatar-se'}
                  </button>
                )}
              </div>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}
