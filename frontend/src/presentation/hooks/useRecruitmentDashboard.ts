import { useCallback, useEffect, useState } from "react";
import { isAxiosError } from "axios";
import { useAppServices } from "../../app/AppServicesContext";
import type { Job, JobApplication } from "../../domain/entities";

type Tab = "search" | "mine" | "applications";

function apiErrorMessage(err: unknown, fallback: string): string {
  if (
    isAxiosError(err) &&
    err.response?.data &&
    typeof err.response.data === "object" &&
    "error" in err.response.data
  ) {
    return String((err.response.data as { error?: string }).error ?? fallback);
  }
  return fallback;
}

export function useRecruitmentDashboard() {
  const { recruitmentUseCases } = useAppServices();
  const [tab, setTab] = useState<Tab>("search");
  const [jobs, setJobs] = useState<Job[]>([]);
  const [myJobs, setMyJobs] = useState<Job[]>([]);
  const [applications, setApplications] = useState<JobApplication[]>([]);
  const [q, setQ] = useState("");
  const [loading, setLoading] = useState(false);
  const [msg, setMsg] = useState<{ type: "ok" | "err"; text: string } | null>(null);
  const [title, setTitle] = useState("");
  const [description, setDescription] = useState("");
  const [appliedJobIds, setAppliedJobIds] = useState<Set<number>>(() => new Set());

  const flash = useCallback((type: "ok" | "err", text: string) => {
    setMsg({ type, text });
    setTimeout(() => setMsg(null), 4000);
  }, []);

  const loadSearch = useCallback(async () => {
    setLoading(true);
    try {
      const data = await recruitmentUseCases.searchJobs(q);
      setJobs(data);
    } catch {
      flash("err", "Erro ao buscar vagas.");
    } finally {
      setLoading(false);
    }
  }, [q, flash, recruitmentUseCases]);

  const loadMyJobs = useCallback(async () => {
    try {
      const data = await recruitmentUseCases.myJobs();
      setMyJobs(data);
    } catch {
      flash("err", "Erro ao carregar suas vagas.");
    }
  }, [flash, recruitmentUseCases]);

  const loadApplications = useCallback(async () => {
    try {
      const data = await recruitmentUseCases.myApplications();
      setApplications(data);
      setAppliedJobIds(new Set(data.map((a) => a.job_id)));
    } catch {
      flash("err", "Erro ao carregar candidaturas.");
    }
  }, [flash, recruitmentUseCases]);

  useEffect(() => {
    if (tab === "mine") void loadMyJobs();
    if (tab === "applications") void loadApplications();
  }, [tab, loadMyJobs, loadApplications]);

  useEffect(() => {
    if (tab !== "search") return;
    void loadSearch();
    void loadApplications();
  }, [tab]); // eslint-disable-line react-hooks/exhaustive-deps

  const createJob = useCallback(
    async (e: React.FormEvent) => {
      e.preventDefault();
      setMsg(null);
      try {
        await recruitmentUseCases.createJob(title, description);
        setTitle("");
        setDescription("");
        flash("ok", "Vaga publicada.");
        void loadMyJobs();
        void loadSearch();
        setTab("mine");
      } catch (err) {
        flash("err", apiErrorMessage(err, "Erro ao criar vaga"));
      }
    },
    [title, description, flash, loadMyJobs, loadSearch, recruitmentUseCases]
  );

  const apply = useCallback(
    async (jobId: number) => {
      try {
        await recruitmentUseCases.applyToJob(jobId);
        flash("ok", "Candidatura enviada.");
        setAppliedJobIds((prev) => new Set(prev).add(jobId));
        void loadApplications();
      } catch (err) {
        flash("err", apiErrorMessage(err, "Não foi possível candidatar-se"));
      }
    },
    [flash, loadApplications, recruitmentUseCases]
  );

  return {
    tab,
    setTab,
    jobs,
    myJobs,
    applications,
    q,
    setQ,
    loading,
    msg,
    title,
    setTitle,
    description,
    setDescription,
    appliedJobIds,
    loadSearch,
    createJob,
    apply,
  };
}
