import type { AxiosInstance } from "axios";
import type { JobGateway } from "../../application/ports/JobGateway";
import type { Job } from "../../domain/entities";

export function createJobGatewayHttp(http: AxiosInstance): JobGateway {
  return {
    async search(query) {
      const { data } = await http.get<Job[]>("/jobs", {
        params: { q: query.trim() || undefined },
      });
      return data;
    },
    async create(input) {
      const { data } = await http.post<Job>("/jobs", input);
      return data;
    },
    async mine() {
      const { data } = await http.get<Job[]>("/jobs/mine");
      return data;
    },
  };
}
