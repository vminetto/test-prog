/** Entidades / value objects do domínio (independentes de HTTP ou UI). */

export type User = {
  id: number;
  email: string;
};

export type JobOwner = {
  id: number;
  email: string;
};

export type Job = {
  id: number;
  title: string;
  description: string;
  user_id: number;
  owner?: JobOwner;
  created_at: string;
};

export type JobApplication = {
  id: number;
  job_id: number;
  job?: Job;
  created_at: string;
};
