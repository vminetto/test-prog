import type { Job } from "../../domain/entities";

/** Port: vagas via API. */
export interface JobGateway {
  search(query: string): Promise<Job[]>;
  create(input: { title: string; description: string }): Promise<Job>;
  mine(): Promise<Job[]>;
}
