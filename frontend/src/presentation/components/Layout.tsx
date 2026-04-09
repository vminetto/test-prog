import { Link, Outlet } from "react-router-dom";
import { useAuth } from "../auth/AuthContext";
import styles from "./Layout.module.css";

export function Layout() {
  const { user, logout } = useAuth();

  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <Link to="/" className={styles.brand}>
          Recrutamento
        </Link>
        <div className={styles.userRow}>
          <span className={styles.email}>{user?.email}</span>
          <button type="button" className={styles.btnGhost} onClick={logout}>
            Sair
          </button>
        </div>
      </header>
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  );
}
