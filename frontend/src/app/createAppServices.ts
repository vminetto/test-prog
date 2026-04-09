/**
 * Fábrica de serviços da aplicação. Use `createDefaultAppServices()` em produção
 * ou monte um objeto `AppServices` com fakes em testes.
 */
import { createAuthUseCases, type AuthUseCases } from "../application/use-cases/auth.usecase";
import { createRecruitmentUseCases, type RecruitmentUseCases } from "../application/use-cases/recruitment.usecase";
import { createAuthGatewayHttp } from "../infrastructure/http/authGateway.http";
import { createHttpClient } from "../infrastructure/http/axiosClient";
import { createJobApplicationGatewayHttp } from "../infrastructure/http/jobApplicationGateway.http";
import { createJobGatewayHttp } from "../infrastructure/http/jobGateway.http";
import { createLocalTokenStore } from "../infrastructure/storage/localTokenStore";

export type AppServices = {
  authUseCases: AuthUseCases;
  recruitmentUseCases: RecruitmentUseCases;
};

export function createDefaultAppServices(): AppServices {
  const tokenStore = createLocalTokenStore();
  const http = createHttpClient(tokenStore);
  const authGateway = createAuthGatewayHttp(http);
  const jobGateway = createJobGatewayHttp(http);
  const jobApplicationGateway = createJobApplicationGatewayHttp(http);

  return {
    authUseCases: createAuthUseCases(authGateway, tokenStore),
    recruitmentUseCases: createRecruitmentUseCases(jobGateway, jobApplicationGateway),
  };
}
