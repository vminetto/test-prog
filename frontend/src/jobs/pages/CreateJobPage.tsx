import { useState } from 'react';
import { useCreateJob } from '../hooks/useCreateJob';
import {
  Container,
  Header,
  Title,
  FormContainer,
  Form,
  FormGroup,
  Label,
  Input,
  TextArea,
  ActionButton,
} from '../styles/Jobs.styles';

export function CreateJobPage() {
  const [fields, setFields] = useState({
    title: '',
    company: '',
    location: '',
    salary: '',
    description: '',
  });
  const { createJob, loading } = useCreateJob();

  function handleChange(e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) {
    setFields(prev => ({ ...prev, [e.target.name]: e.target.value }));
  }

  function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    createJob({ ...fields, salary: Number(fields.salary) || 0 });
  }

  return (
    <Container>
      <Header>
        <Title>Publicar nova vaga</Title>
      </Header>

      <FormContainer>
        <Form onSubmit={handleSubmit}>
          <FormGroup>
            <Label htmlFor="title">Título da vaga</Label>
            <Input
              id="title"
              name="title"
              type="text"
              placeholder="ex: Engenheiro Frontend Sênior"
              value={fields.title}
              onChange={handleChange}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="company">Empresa</Label>
            <Input
              id="company"
              name="company"
              type="text"
              placeholder="ex: Tech Corp"
              value={fields.company}
              onChange={handleChange}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="location">Localidade</Label>
            <Input
              id="location"
              name="location"
              type="text"
              placeholder="ex: Remoto, São Paulo"
              value={fields.location}
              onChange={handleChange}
              required
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="salary">Salário (mensal/anual)</Label>
            <Input
              id="salary"
              name="salary"
              type="number"
              placeholder="0"
              value={fields.salary}
              onChange={handleChange}
              min="0"
            />
          </FormGroup>

          <FormGroup>
            <Label htmlFor="description">Descrição da vaga</Label>
            <TextArea
              id="description"
              name="description"
              placeholder="Descreva as responsabilidades e requisitos..."
              value={fields.description}
              onChange={handleChange}
              required
            />
          </FormGroup>

          <ActionButton type="submit" disabled={loading}>
            {loading ? 'Publicando...' : 'Publicar vaga'}
          </ActionButton>
        </Form>
      </FormContainer>
    </Container>
  );
}
