export type UserRole = 'admin' | 'company' | 'professional';

export interface User {
  id: number;
  email: string;
  role: UserRole;
  name: string;
  phone: string;
  company_name: string;
  cnpj: string;
  linkedin: string;
  created_at: string;
}

export interface Job {
  id: number;
  title: string;
  description: string;
  company: string;
  location: string;
  salary: string;
  user_id: number;
  created_at: string;
  updated_at: string;
  user?: User;
}

export interface Application {
  id: number;
  user_id: number;
  job_id: number;
  status: 'pending' | 'reviewed' | 'accepted' | 'rejected';
  message: string;
  created_at: string;
  updated_at: string;
  job?: Job;
  user?: User;
}

export interface AuthResponse {
  token: string;
  user: User;
}
