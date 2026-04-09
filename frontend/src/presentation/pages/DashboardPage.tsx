import { useAuth } from "../auth/AuthContext";
import { useRecruitmentDashboard } from "../hooks/useRecruitmentDashboard";
import styles from "./DashboardPage.module.css";

export function DashboardPage() {
  const { user } = useAuth();
  const {
    tab,
    setTab,
    jobs,
    myJobs,
    applications,
    q,
    setQ,
    loading,
    msg,
    title,
    setTitle,
    description,
    setDescription,
    appliedJobIds,
    loadSearch,
    createJob,
    apply,
  } = useRecruitmentDashboard();

  return (
    <div className={styles.page}>
      <h1 className={styles.h1}>Painel</h1>
      <p className={styles.lead}>
        Busque vagas, publique oportunidades e acompanhe suas candidaturas.
      </p>

      <nav className={styles.tabs} aria-label="Seções">
        <button
          type="button"
          className={tab === "search" ? styles.tabActive : styles.tab}
          onClick={() => setTab("search")}
        >
          Buscar vagas
        </button>
        <button
          type="button"
          className={tab === "mine" ? styles.tabActive : styles.tab}
          onClick={() => setTab("mine")}
        >
          Minhas vagas
        </button>
        <button
          type="button"
          className={tab === "applications" ? styles.tabActive : styles.tab}
          onClick={() => setTab("applications")}
        >
          Minhas candidaturas
        </button>
      </nav>

      {msg ? (
        <div className={msg.type === "ok" ? styles.bannerOk : styles.bannerErr} role="status">
          {msg.text}
        </div>
      ) : null}

      {tab === "search" && (
        <section className={styles.section} aria-labelledby="search-heading">
          <h2 id="search-heading" className={styles.h2}>
            Buscar vagas
          </h2>
          <div className={styles.searchRow}>
            <input
              className={styles.input}
              type="search"
              placeholder="Palavras no título ou descrição…"
              value={q}
              onChange={(e) => setQ(e.target.value)}
              onKeyDown={(e) => e.key === "Enter" && void loadSearch()}
            />
            <button type="button" className={styles.btnPrimary} onClick={() => void loadSearch()}>
              Buscar
            </button>
          </div>
          {loading ? <p className={styles.muted}>Carregando…</p> : null}
          <ul className={styles.list}>
            {jobs.map((j) => (
              <li key={j.id} className={styles.card}>
                <h3 className={styles.cardTitle}>{j.title}</h3>
                <p className={styles.cardMeta}>
                  {j.owner?.email ? `Publicada por ${j.owner.email}` : `ID anunciante ${j.user_id}`}
                </p>
                {j.description ? <p className={styles.cardBody}>{j.description}</p> : null}
                <div className={styles.cardActions}>
                  {j.user_id === user?.id ? (
                    <span className={styles.badge}>Sua vaga</span>
                  ) : appliedJobIds.has(j.id) ? (
                    <span className={styles.appliedLabel} aria-live="polite">
                      Candidatou-se
                    </span>
                  ) : (
                    <button type="button" className={styles.btnSmall} onClick={() => void apply(j.id)}>
                      Candidatar-se
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
          {!loading && jobs.length === 0 ? (
            <p className={styles.muted}>Nenhuma vaga encontrada.</p>
          ) : null}
        </section>
      )}

      {tab === "mine" && (
        <section className={styles.section} aria-labelledby="mine-heading">
          <h2 id="mine-heading" className={styles.h2}>
            Nova vaga
          </h2>
          <form className={styles.form} onSubmit={createJob}>
            <div className={styles.field}>
              <label className={styles.label} htmlFor="job-title">
                Título
              </label>
              <input
                id="job-title"
                className={styles.input}
                value={title}
                onChange={(e) => setTitle(e.target.value)}
                required
              />
            </div>
            <div className={styles.field}>
              <label className={styles.label} htmlFor="job-desc">
                Descrição
              </label>
              <textarea
                id="job-desc"
                className={styles.textarea}
                rows={4}
                value={description}
                onChange={(e) => setDescription(e.target.value)}
              />
            </div>
            <button type="submit" className={styles.btnPrimary}>
              Publicar vaga
            </button>
          </form>

          <h2 className={styles.h2Sub}>Suas publicações</h2>
          <ul className={styles.list}>
            {myJobs.map((j) => (
              <li key={j.id} className={styles.card}>
                <h3 className={styles.cardTitle}>{j.title}</h3>
                {j.description ? <p className={styles.cardBody}>{j.description}</p> : null}
              </li>
            ))}
          </ul>
          {myJobs.length === 0 ? <p className={styles.muted}>Você ainda não publicou vagas.</p> : null}
        </section>
      )}

      {tab === "applications" && (
        <section className={styles.section} aria-labelledby="app-heading">
          <h2 id="app-heading" className={styles.h2}>
            Minhas candidaturas
          </h2>
          <ul className={styles.list}>
            {applications.map((a) => (
              <li key={a.id} className={styles.card}>
                <h3 className={styles.cardTitle}>{a.job?.title ?? `Vaga #${a.job_id}`}</h3>
                {a.job?.description ? (
                  <p className={styles.cardBody}>{a.job.description}</p>
                ) : null}
              </li>
            ))}
          </ul>
          {applications.length === 0 ? (
            <p className={styles.muted}>Você ainda não se candidatou a nenhuma vaga.</p>
          ) : null}
        </section>
      )}
    </div>
  );
}
