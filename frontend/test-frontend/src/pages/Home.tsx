import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import api from '../api/axios';
import { useAuth } from '../context/AuthContext';

interface Job {
  id: number;
  title: string;
  description: string;
  created_at: string;
}

interface Application {
  id: number;
  job_id: number;
  job_title: string;
  applied_at: string;
}

export default function Home() {
  const { logout } = useAuth();
  const [tab, setTab] = useState<'jobs' | 'applications'>('jobs');
  const [jobs, setJobs] = useState<Job[]>([]);
  const [applications, setApplications] = useState<Application[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (tab === 'jobs') {
      setLoading(true);
      api.get('/my-jobs')
        .then((r) => setJobs(r.data || []))
        .finally(() => setLoading(false));
    } else {
      setLoading(true);
      api.get('/my-applications')
        .then((r) => setApplications(r.data || []))
        .finally(() => setLoading(false));
    }
  }, [tab]);

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>Recrutamento & Seleção</h1>
        <nav className="header-nav">
          <Link to="/jobs" className="btn-secondary">Buscar Vagas</Link>
          <Link to="/jobs/new" className="btn-secondary">Publicar Vaga</Link>
          <button onClick={logout} className="btn-outline">Sair</button>
        </nav>
      </header>

      <main className="main-content">
        <div className="tabs">
          <button
            className={`tab ${tab === 'jobs' ? 'active' : ''}`}
            onClick={() => setTab('jobs')}
          >
            Minhas Vagas
          </button>
          <button
            className={`tab ${tab === 'applications' ? 'active' : ''}`}
            onClick={() => setTab('applications')}
          >
            Minhas Candidaturas
          </button>
        </div>

        {loading && <p className="loading">Carregando...</p>}

        {!loading && tab === 'jobs' && (
          <div className="list">
            {jobs.length === 0 ? (
              <p className="empty">Nenhuma vaga publicada ainda. <Link to="/jobs/new">Publicar vaga</Link></p>
            ) : (
              jobs.map((job) => (
                <div key={job.id} className="card">
                  <h3>{job.title}</h3>
                  <p>{job.description}</p>
                  <span className="date">{new Date(job.created_at).toLocaleDateString('pt-BR')}</span>
                </div>
              ))
            )}
          </div>
        )}

        {!loading && tab === 'applications' && (
          <div className="list">
            {applications.length === 0 ? (
              <p className="empty">Nenhuma candidatura ainda. <Link to="/jobs">Buscar vagas</Link></p>
            ) : (
              applications.map((app) => (
                <div key={app.id} className="card">
                  <h3>{app.job_title}</h3>
                  <span className="date">Candidatura em: {new Date(app.applied_at).toLocaleDateString('pt-BR')}</span>
                </div>
              ))
            )}
          </div>
        )}
      </main>
    </div>
  );
}
