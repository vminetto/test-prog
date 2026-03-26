import { Outlet } from 'react-router';
import { useAuth } from '../hooks/useAuth';
import {
  Nav,
  NavContainer,
  Logo,
  NavLinks,
  StyledNavLink,
  UserMenu,
  LogoutButton,
} from './Navbar.styles';

export function MainLayout() {
  const { user, logout } = useAuth();

  return (
    <>
      <Nav>
        <NavContainer>
          <Logo to="/dashboard/vagas">Recruit</Logo>
          <NavLinks>
            <StyledNavLink to="/dashboard/vagas" end>Vagas</StyledNavLink>
            <StyledNavLink to="/dashboard/vagas/minhas-vagas">Minhas vagas</StyledNavLink>
            <StyledNavLink to="/dashboard/candidaturas">Minhas candidaturas</StyledNavLink>
          </NavLinks>
          <UserMenu>
            <span style={{ fontSize: '14px', color: '#888' }}>{user?.email}</span>
            <LogoutButton onClick={logout}>Sair</LogoutButton>
          </UserMenu>
        </NavContainer>
      </Nav>
      <main>
        <Outlet />
      </main>
    </>
  );
}
