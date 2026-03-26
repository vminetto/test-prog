import { useState } from 'react';
import { Link } from 'react-router';
import { useAuthFlow } from '../hooks/useAuthFlow';
import {
  AuthContainer,
  AuthCard,
  Header,
  Title,
  Subtitle,
  Form,
  FormGroup,
  Label,
  Input,
  Button,
  FooterText,
} from '../styles/Auth.styles';

export function LoginPage() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const { handleLogin, loading } = useAuthFlow();

  function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    handleLogin({ email, password });
  }

  return (
    <AuthContainer>
      <AuthCard>
        <Header>
          <Title>Entrar</Title>
          <Subtitle>Bem-vindo de volta! Insira seus dados para continuar.</Subtitle>
        </Header>

        <Form onSubmit={onSubmit}>
          <FormGroup>
            <Label htmlFor="email">E-mail</Label>
            <Input
              id="email"
              type="email"
              placeholder="seu@email.com"
              value={email}
              onChange={e => setEmail(e.target.value)}
              disabled={loading}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="password">Senha</Label>
            <Input
              id="password"
              type="password"
              placeholder="••••••••"
              value={password}
              onChange={e => setPassword(e.target.value)}
              disabled={loading}
              required
            />
          </FormGroup>

          <Button type="submit" disabled={loading}>
            {loading ? 'Entrando...' : 'Entrar'}
          </Button>

          <FooterText>
            Não tem uma conta? <Link to="/auth/cadastro">Cadastre-se</Link>
          </FooterText>
        </Form>
      </AuthCard>
    </AuthContainer>
  );
}
