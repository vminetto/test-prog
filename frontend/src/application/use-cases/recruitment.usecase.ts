import type { JobGateway } from "../ports/JobGateway";
import type { JobApplicationGateway } from "../ports/JobApplicationGateway";
import type { Job, JobApplication } from "../../domain/entities";

export type RecruitmentUseCases = {
  searchJobs(query: string): Promise<Job[]>;
  createJob(title: string, description: string): Promise<Job>;
  myJobs(): Promise<Job[]>;
  myApplications(): Promise<JobApplication[]>;
  applyToJob(jobId: number): Promise<void>;
};

export function createRecruitmentUseCases(
  jobs: JobGateway,
  applications: JobApplicationGateway
): RecruitmentUseCases {
  return {
    searchJobs: (query) => jobs.search(query),
    createJob: (title, description) => jobs.create({ title, description }),
    myJobs: () => jobs.mine(),
    myApplications: () => applications.mine(),
    applyToJob: (jobId) => applications.apply(jobId),
  };
}
