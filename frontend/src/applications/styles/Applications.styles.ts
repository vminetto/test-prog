import styled from 'styled-components';

export const Container = styled.div`
  max-width: 1024px;
  margin: 0 auto;
  padding: 48px 24px;
  width: 100%;
`;

export const Header = styled.div`
  margin-bottom: 40px;
`;

export const Title = styled.h1`
  font-size: 28px;
  font-weight: 500;
  color: #121212;
  letter-spacing: -0.02em;
  margin: 0;
`;

export const ApplicationsList = styled.div`
  display: flex;
  flex-direction: column;
  gap: 16px;
`;

export const ApplicationCard = styled.div`
  padding: 20px 24px;
  border: 1px solid #E5E5E5;
  border-radius: 12px;
  background-color: #FFFFFF;
  display: flex;
  justify-content: space-between;
  align-items: center;
`;

export const JobInfo = styled.div`
  display: flex;
  flex-direction: column;
  gap: 8px;
`;

export const JobTitle = styled.h2`
  font-size: 18px;
  font-weight: 500;
  color: #121212;
  margin: 0;
`;

export const JobCompany = styled.p`
  font-size: 14px;
  color: #888888;
  margin: 0;
`;

export const StatusBadge = styled.span<{ status: 'pending' | 'reviewed' | 'rejected' }>`
  padding: 6px 12px;
  font-size: 12px;
  font-weight: 500;
  border-radius: 16px;

  color: ${({ status }) => {
    if (status === 'rejected') return '#D32F2F';
    if (status === 'reviewed') return '#388E3C';
    return '#121212';
  }};

  background-color: ${({ status }) => {
    if (status === 'rejected') return '#FFCDD2';
    if (status === 'reviewed') return '#C8E6C9';
    return '#E5E5E5';
  }};
`;

export const EmptyState = styled.div`
  text-align: center;
  padding: 64px 0;
  color: #888888;
  font-size: 15px;
`;
