export interface Job {
  id: string;
  title: string;
  description: string;
  company: string;
  location: string;
  salary: number;
  status: 'open' | 'closed';
  createdAt: string;
}

export interface CreateJobDTO {
  title: string;
  description: string;
  company: string;
  location: string;
  salary: number;
}
