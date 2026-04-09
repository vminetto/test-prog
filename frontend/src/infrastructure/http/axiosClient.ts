import axios, { type AxiosInstance } from "axios";
import type { TokenStore } from "../../application/ports/TokenStore";

export function createHttpClient(tokenStore: TokenStore): AxiosInstance {
  const client = axios.create({
    baseURL: "/api",
    headers: { "Content-Type": "application/json" },
  });
  client.interceptors.request.use((config) => {
    const t = tokenStore.get();
    if (t) config.headers.Authorization = `Bearer ${t}`;
    return config;
  });
  return client;
}
