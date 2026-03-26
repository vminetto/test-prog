import { useState, useEffect, FormEvent } from 'react';
import { AxiosError } from 'axios';
import { useAuth } from '../../contexts/AuthContext';
import api from '../../api/axios';
import { User, UserRole } from '../../types';
import { toast } from '../../components/Toast';
import styles from '../Dashboard.module.css';

const roleLabel: Record<UserRole, string> = {
  admin: 'Admin',
  company: 'Empresa',
  professional: 'Profissional',
};

const roleColors: Record<UserRole, { bg: string; color: string }> = {
  admin:        { bg: '#fef3c7', color: '#92400e' },
  company:      { bg: '#dbeafe', color: '#1e40af' },
  professional: { bg: '#d1fae5', color: '#065f46' },
};

export default function AdminDashboard() {
  const { user: me, logout } = useAuth();
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(false);
  const [search, setSearch] = useState('');
  const [editing, setEditing] = useState<User | null>(null);
  const [form, setForm] = useState({ name: '', role: 'professional' as UserRole, phone: '', company_name: '', cnpj: '', linkedin: '' });
  const [saving, setSaving] = useState(false);

  useEffect(() => { fetchUsers(); }, []);

  const fetchUsers = async () => {
    setLoading(true);
    try {
      const res = await api.get<User[]>('/admin/users');
      setUsers(res.data);
    } catch {
      toast('Erro ao carregar usuários', 'error');
    } finally {
      setLoading(false);
    }
  };

  const openEdit = (u: User) => {
    setEditing(u);
    setForm({ name: u.name, role: u.role, phone: u.phone, company_name: u.company_name, cnpj: u.cnpj, linkedin: u.linkedin });
  };

  const handleSave = async (e: FormEvent) => {
    e.preventDefault();
    if (!editing) return;
    setSaving(true);
    try {
      await api.put(`/admin/users/${editing.id}`, form);
      toast('Usuário atualizado com sucesso', 'success');
      setEditing(null);
      fetchUsers();
    } catch (err) {
      const axiosErr = err as AxiosError<{ error: string }>;
      toast(axiosErr.response?.data?.error || 'Erro ao salvar', 'error');
    } finally {
      setSaving(false);
    }
  };

  const filtered = users.filter((u) =>
    u.email.toLowerCase().includes(search.toLowerCase()) ||
    u.name.toLowerCase().includes(search.toLowerCase())
  );

  return (
    <div className={styles.layout}>
      <header className={styles.header}>
        <div className={styles.headerContent}>
          <div className={styles.logo}>
            <span className={styles.logoIcon}>💼</span>
            <span className={styles.logoText}>Recrutamento & Seleção</span>
          </div>
          <div className={styles.headerRight}>
            <span style={{ fontSize: 13, opacity: 0.7, background: '#fef3c7', color: '#92400e', padding: '3px 10px', borderRadius: 20, fontWeight: 600 }}>Admin</span>
            <span className={styles.userEmail}>{me?.email}</span>
            <button onClick={logout} className={styles.logoutBtn}>Sair</button>
          </div>
        </div>
      </header>

      <main className={styles.main}>
        <div className={styles.sectionHeader}>
          <h2 className={styles.sectionTitle}>Usuários Cadastrados</h2>
          <input
            type="text"
            placeholder="Buscar por nome ou email..."
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            className={styles.searchInput}
          />
        </div>

        {loading ? (
          <p className={styles.emptyMsg}>Carregando...</p>
        ) : (
          <div style={{ overflowX: 'auto' }}>
            <table style={{ width: '100%', borderCollapse: 'collapse', background: 'white', borderRadius: 12, overflow: 'hidden', boxShadow: '0 1px 4px rgba(0,0,0,0.08)' }}>
              <thead>
                <tr style={{ background: '#f8f9fa', borderBottom: '2px solid #eee' }}>
                  {['Nome', 'Email', 'Perfil', 'Empresa / LinkedIn', 'Telefone', 'Cadastro', ''].map((h) => (
                    <th key={h} style={{ padding: '12px 16px', textAlign: 'left', fontSize: 13, fontWeight: 600, color: '#555' }}>{h}</th>
                  ))}
                </tr>
              </thead>
              <tbody>
                {filtered.map((u) => (
                  <tr key={u.id} style={{ borderBottom: '1px solid #f0f0f0' }}>
                    <td style={{ padding: '12px 16px', fontWeight: 500 }}>{u.name || '—'}</td>
                    <td style={{ padding: '12px 16px', fontSize: 14, color: '#555' }}>{u.email}</td>
                    <td style={{ padding: '12px 16px' }}>
                      <span style={{ ...roleColors[u.role], padding: '3px 10px', borderRadius: 20, fontSize: 12, fontWeight: 600 }}>
                        {roleLabel[u.role]}
                      </span>
                    </td>
                    <td style={{ padding: '12px 16px', fontSize: 13, color: '#666' }}>
                      {u.company_name || u.linkedin || '—'}
                    </td>
                    <td style={{ padding: '12px 16px', fontSize: 13, color: '#666' }}>{u.phone || '—'}</td>
                    <td style={{ padding: '12px 16px', fontSize: 12, color: '#aaa' }}>
                      {new Date(u.created_at).toLocaleDateString('pt-BR')}
                    </td>
                    <td style={{ padding: '12px 16px' }}>
                      <button className={styles.editBtn} onClick={() => openEdit(u)}>Editar</button>
                    </td>
                  </tr>
                ))}
                {filtered.length === 0 && (
                  <tr>
                    <td colSpan={7} style={{ padding: '48px', textAlign: 'center', color: '#aaa' }}>
                      Nenhum usuário encontrado.
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>
        )}
      </main>

      {/* Modal editar usuário */}
      {editing && (
        <div className={styles.overlay} onClick={() => setEditing(null)}>
          <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
            <h2 className={styles.modalTitle}>Editar Usuário</h2>
            <p style={{ fontSize: 13, color: '#888', marginBottom: 16 }}>{editing.email}</p>

            <form onSubmit={handleSave} className={styles.modalForm}>
              <div className={styles.field}>
                <label className={styles.label}>Nome *</label>
                <input type="text" required className={styles.input} value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} />
              </div>

              <div className={styles.field}>
                <label className={styles.label}>Perfil *</label>
                <select
                  className={styles.input}
                  value={form.role}
                  onChange={(e) => setForm({ ...form, role: e.target.value as UserRole })}
                  style={{ cursor: 'pointer' }}
                >
                  <option value="professional">Profissional</option>
                  <option value="company">Empresa</option>
                  <option value="admin">Admin</option>
                </select>
              </div>

              <div className={styles.field}>
                <label className={styles.label}>Telefone</label>
                <input type="text" className={styles.input} value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
              </div>

              {form.role === 'company' && (
                <>
                  <div className={styles.field}>
                    <label className={styles.label}>Nome da Empresa</label>
                    <input type="text" className={styles.input} value={form.company_name} onChange={(e) => setForm({ ...form, company_name: e.target.value })} />
                  </div>
                  <div className={styles.field}>
                    <label className={styles.label}>CNPJ</label>
                    <input type="text" className={styles.input} value={form.cnpj} onChange={(e) => setForm({ ...form, cnpj: e.target.value })} />
                  </div>
                </>
              )}

              {form.role === 'professional' && (
                <div className={styles.field}>
                  <label className={styles.label}>LinkedIn</label>
                  <input type="text" className={styles.input} value={form.linkedin} onChange={(e) => setForm({ ...form, linkedin: e.target.value })} />
                </div>
              )}

              <div className={styles.modalActions}>
                <button type="button" className={styles.cancelBtn} onClick={() => setEditing(null)}>Cancelar</button>
                <button type="submit" className={styles.primaryBtn} disabled={saving}>
                  {saving ? 'Salvando...' : 'Salvar'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}
    </div>
  );
}
