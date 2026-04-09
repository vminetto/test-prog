import type { AxiosInstance } from "axios";
import type { JobApplicationGateway } from "../../application/ports/JobApplicationGateway";
import type { JobApplication } from "../../domain/entities";

export function createJobApplicationGatewayHttp(http: AxiosInstance): JobApplicationGateway {
  return {
    async apply(jobId) {
      await http.post(`/jobs/${jobId}/apply`);
    },
    async mine() {
      const { data } = await http.get<JobApplication[]>("/applications/mine");
      return data;
    },
  };
}
