export const logout = () => {
  localStorage.removeItem('@Recruit:token');
  localStorage.removeItem('@Recruit:user');
  window.location.href = '/auth/login';
};
