import type { JobApplication } from "../../domain/entities";

/** Port: candidaturas via API. */
export interface JobApplicationGateway {
  apply(jobId: number): Promise<void>;
  mine(): Promise<JobApplication[]>;
}
