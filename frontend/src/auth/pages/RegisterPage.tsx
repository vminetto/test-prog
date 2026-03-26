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

export function RegisterPage() {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const { handleRegister, loading } = useAuthFlow();

  function onSubmit(e: React.FormEvent) {
    e.preventDefault();
    handleRegister({ email, password });
  }

  return (
    <AuthContainer>
      <AuthCard>
        <Header>
          <Title>Criar conta</Title>
          <Subtitle>Comece sua jornada conosco hoje.</Subtitle>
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
              placeholder="Mínimo 8 caracteres"
              value={password}
              onChange={e => setPassword(e.target.value)}
              disabled={loading}
              required
              minLength={8}
            />
          </FormGroup>

          <Button type="submit" disabled={loading}>
            {loading ? 'Criando conta...' : 'Criar conta'}
          </Button>

          <FooterText>
            Já tem uma conta? <Link to="/auth/login">Entrar</Link>
          </FooterText>
        </Form>
      </AuthCard>
    </AuthContainer>
  );
}
