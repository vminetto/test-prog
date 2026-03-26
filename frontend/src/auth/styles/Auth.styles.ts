import styled from 'styled-components';

export const AuthContainer = styled.div`
  display: flex;
  min-height: 100vh;
  align-items: center;
  justify-content: center;
  background-color: #FFFFFF;
  padding: 24px;
`;

export const AuthCard = styled.div`
  width: 100%;
  max-width: 440px;
  padding: 48px;
  display: flex;
  flex-direction: column;
  gap: 32px;
  border: 1px solid #E5E5E5;
  border-radius: 12px;
  background-color: #FFFFFF;
`;

export const Header = styled.div`
  display: flex;
  flex-direction: column;
  gap: 8px;
`;

export const Title = styled.h1`
  font-size: 24px;
  font-weight: 500;
  color: #121212;
  letter-spacing: -0.02em;
  margin: 0;
`;

export const Subtitle = styled.p`
  font-size: 15px;
  font-weight: 400;
  color: #888888;
  margin: 0;
  line-height: 1.5;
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
  padding: 14px 16px;
  font-size: 15px;
  color: #121212;
  background-color: #FFFFFF;
  border: 1px solid #E5E5E5;
  border-radius: 8px;
  outline: none;
  transition: all 0.2s ease;

  &::placeholder {
    color: #888888;
  }

  &:focus {
    border-color: #121212;
  }

  &:disabled {
    opacity: 0.6;
    cursor: not-allowed;
  }
`;

export const Button = styled.button`
  width: 100%;
  padding: 14px 24px;
  font-size: 15px;
  font-weight: 500;
  color: #FFFFFF;
  background-color: #121212;
  border: none;
  border-radius: 8px;
  cursor: pointer;
  transition: opacity 0.2s ease;
  display: flex;
  align-items: center;
  justify-content: center;

  &:hover {
    opacity: 0.85;
  }

  &:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }
`;

export const ErrorText = styled.span`
  font-size: 13px;
  color: #D32F2F;
  margin-top: -8px;
`;

export const FooterText = styled.p`
  font-size: 14px;
  color: #888888;
  text-align: center;
  margin: 0;
  margin-top: 16px;

  a {
    color: #121212;
    font-weight: 500;
    text-decoration: none;

    &:hover {
      text-decoration: underline;
    }
  }
`;
