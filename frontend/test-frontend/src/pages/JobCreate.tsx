import { useState } from 'react';
import type { FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import api from '../api/axios';
import { useAuth } from '../context/AuthContext';

export default function JobCreate() {
  const { logout } = useAuth();
  const navigate = useNavigate();
  const [title, setTitle] = useState('');
  const [description, setDescription] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.post('/jobs', { title, description });
      navigate('/');
    } catch {
      setError('Erro ao publicar vaga.');
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>Publicar Vaga</h1>
        <nav className="header-nav">
          <Link to="/" className="btn-secondary">Início</Link>
          <Link to="/jobs" className="btn-secondary">Buscar Vagas</Link>
          <button onClick={logout} className="btn-outline">Sair</button>
        </nav>
      </header>

      <main className="main-content">
        <div className="form-card">
          <form onSubmit={handleSubmit}>
            <div className="form-group">
              <label>Título da Vaga</label>
              <input
                type="text"
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
                placeholder="Ex: Desenvolvedor Frontend React"
              />
            </div>
            <div className="form-group">
              <label>Descrição</label>
              <textarea
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                required
                placeholder="Descreva os requisitos e responsabilidades..."
                rows={6}
              />
            </div>
            {error && <p className="error">{error}</p>}
            <button type="submit" className="btn-primary" disabled={loading}>
              {loading ? 'Publicando...' : 'Publicar Vaga'}
            </button>
          </form>
        </div>
      </main>
    </div>
  );
}
