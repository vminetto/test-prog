import styled from 'styled-components';

export const Container = styled.div`
  max-width: 1024px;
  margin: 0 auto;
  padding: 48px 24px;
  width: 100%;
`;

export const Header = styled.div`
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
`;

export const Title = styled.h1`
  font-size: 28px;
  font-weight: 500;
  color: #121212;
  letter-spacing: -0.02em;
  margin: 0;
`;

export const ActionButton = styled.button`
  padding: 12px 20px;
  font-size: 14px;
  font-weight: 500;
  color: #FFFFFF;
  background-color: #121212;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  transition: opacity 0.2s ease;
  white-space: nowrap;

  &:hover {
    opacity: 0.85;
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

export const SearchBar = styled.input`
  width: 100%;
  padding: 12px 16px;
  font-size: 15px;
  color: #121212;
  background-color: #FFFFFF;
  border: 1px solid #E5E5E5;
  border-radius: 8px;
  outline: none;
  margin-bottom: 32px;
  transition: border-color 0.2s ease;

  &::placeholder {
    color: #888888;
  }

  &:focus {
    border-color: #121212;
  }
`;

export const JobsGrid = styled.div`
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 24px;
`;

export const JobCard = styled.div`
  padding: 24px;
  border: 1px solid #E5E5E5;
  border-radius: 12px;
  background-color: #FFFFFF;
  display: flex;
  flex-direction: column;
  gap: 16px;
  transition: transform 0.2s ease, box-shadow 0.2s ease;

  &:hover {
    transform: translateY(-2px);
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.05);
  }
`;

export const JobTitle = styled.h2`
  font-size: 18px;
  font-weight: 500;
  color: #121212;
  margin: 0;
  letter-spacing: -0.01em;
`;

export const JobCompany = styled.p`
  font-size: 14px;
  color: #888888;
  margin: 0;
`;

export const JobDetailsRow = styled.div`
  display: flex;
  gap: 16px;
  margin-top: auto;
  padding-top: 16px;
  border-top: 1px solid #E5E5E5;
`;

export const JobDetail = styled.span`
  font-size: 13px;
  color: #121212;
  font-weight: 500;
`;

export const EmptyState = styled.div`
  text-align: center;
  padding: 64px 0;
  color: #888888;
  font-size: 15px;
`;

export const FormContainer = styled.div`
  max-width: 600px;
  margin: 0 auto;
  background-color: #FFFFFF;
  border: 1px solid #E5E5E5;
  border-radius: 12px;
  padding: 32px;
`;

export const Form = styled.form`
  display: flex;
  flex-direction: column;
  gap: 24px;
`;

export const FormGroup = styled.div`
  display: flex;
  flex-direction: column;
  gap: 8px;
`;

export const Label = styled.label`
  font-size: 13px;
  font-weight: 500;
  color: #121212;
`;

export const Input = styled.input`
  width: 100%;
  padding: 12px 16px;
  font-size: 15px;
  color: #121212;
  background-color: #FFFFFF;
  border: 1px solid #E5E5E5;
  border-radius: 8px;
  outline: none;
  transition: border-color 0.2s ease;

  &::placeholder {
    color: #888888;
  }

  &:focus {
    border-color: #121212;
  }
`;

export const TextArea = styled.textarea`
  width: 100%;
  padding: 12px 16px;
  font-size: 15px;
  color: #121212;
  background-color: #FFFFFF;
  border: 1px solid #E5E5E5;
  border-radius: 8px;
  outline: none;
  min-height: 120px;
  resize: vertical;
  transition: border-color 0.2s ease;
  font-family: inherit;

  &::placeholder {
    color: #888888;
  }

  &:focus {
    border-color: #121212;
  }
`;

export const ApplyButton = styled.button`
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 500;
  color: #FFFFFF;
  background-color: #121212;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  margin-top: 16px;
  transition: opacity 0.2s ease;

  &:hover {
    opacity: 0.85;
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;
