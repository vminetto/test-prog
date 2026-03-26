import styled from 'styled-components';
import { NavLink } from 'react-router';

export const Nav = styled.nav`
  background-color: #FFFFFF;
  border-bottom: 1px solid #E5E5E5;
  padding: 0 24px;
  height: 70px;
  display: flex;
  align-items: center;
  justify-content: space-between;
`;

export const NavContainer = styled.div`
  max-width: 1200px;
  width: 100%;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
`;

export const Logo = styled(NavLink)`
  font-size: 20px;
  font-weight: 700;
  color: #121212;
  text-decoration: none;
  letter-spacing: -0.03em;
`;

export const NavLinks = styled.div`
  display: flex;
  align-items: center;
  gap: 24px;
`;

export const StyledNavLink = styled(NavLink)`
  font-size: 15px;
  font-weight: 500;
  color: #888888;
  text-decoration: none;
  padding: 8px 0;
  position: relative;
  transition: color 0.2s ease;

  &.active {
    color: #121212;
  }

  &:hover {
    color: #121212;
  }
`;

export const UserMenu = styled.div`
  display: flex;
  align-items: center;
  gap: 16px;
`;

export const LogoutButton = styled.button`
  font-size: 15px;
  font-weight: 500;
  color: #121212;
  background: none;
  border: none;
  cursor: pointer;
  padding: 0;

  &:hover {
    opacity: 0.7;
  }
`;
