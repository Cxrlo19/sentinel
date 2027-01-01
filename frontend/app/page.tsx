"use client";

import {
  FormEvent,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from "react";

type App = {
  id: string;
  name: string;
  description: string | null;
  is_active: boolean;
};
type Telemetry = {
  id: number;
  timestamp: string;
  response_time_ms: number;
  request_count: number;
  error_count: number;
  cpu_usage: number;
  memory_usage: number;
};
type Prediction = {
  telemetry_id: number;
  status: "normal" | "anomaly" | "failed" | "skipped";
  anomaly_score: number | null;
  reason: string | null;
  timestamp: string;
};
type Anomaly = {
  id: number;
  telemetry_id: number | null;
  anomaly_score: number;
  observed_at: string;
  detected_at: string;
};
type Alert = {
  id: number;
  status: "open" | "acknowledged" | "resolved";
  severity: string;
  message: string;
  created_at: string;
  acknowledged_at: string | null;
  resolved_at: string | null;
};
type Model = {
  version: number;
  is_active: boolean;
  algorithm: string;
  training_sample_count: number;
  evaluation_metrics: { accuracy?: number; synthetic?: boolean } | null;
};

class ApiError extends Error {
  constructor(
    public status: number,
    message: string,
  ) {
    super(message);
  }
}
async function api<T>(
  token: string,
  path: string,
  method = "GET",
  data?: unknown,
): Promise<T> {
  const res = await fetch("/api/sentinel/" + path, {
    method,
    headers: {
      Authorization: "Bearer " + token,
      "Content-Type": "application/json",
    },
    body: data === undefined ? undefined : JSON.stringify(data),
    cache: "no-store",
  });
  const body = await res.json();
  if (!res.ok) throw new ApiError(res.status, body.error || "Request failed");
  return body as T;
}
const fmt = (date: string) =>
  new Date(date).toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
  });
const pct = (n: number) => n.toFixed(1) + "%";
const label = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
function Badge({ status }: { status: string }) {
  return (
    <span className={"badge " + status}>
      <i />
      {label(status)}
    </span>
  );
}
function Empty({ children }: { children: React.ReactNode }) {
  return <div className="empty">{children}</div>;
}
function Stat({
  name,
  value,
  detail,
}: {
  name: string;
  value: string;
  detail: string;
}) {
  return (
    <div className="stat">
      <p>{name}</p>
      <strong>{value}</strong>
      <small>{detail}</small>
    </div>
  );
}

function Chart({
  rows,
  anomalies,
  metric,
  title,
  unit,
  color,
}: {
  rows: Telemetry[];
  anomalies: Set<number>;
  metric: keyof Pick<
    Telemetry,
    "response_time_ms" | "cpu_usage" | "memory_usage" | "request_count"
  >;
  title: string;
  unit: string;
  color: string;
}) {
  const values = [...rows].reverse();
  const max =
    metric === "cpu_usage" || metric === "memory_usage"
      ? 100
      : Math.max(1, ...values.map((r) => r[metric])) * 1.12;
  const times = values.map((r) => new Date(r.timestamp).getTime());
  const firstTime = times[0] ?? 0;
  const duration = Math.max(1, (times.at(-1) ?? firstTime) - firstTime);
  const x = (i: number) => 44 + ((times[i] - firstTime) * 536) / duration;
  const y = (v: number) => 164 - (v / max) * 133;
  const points = values.map((r, i) => x(i) + "," + y(r[metric])).join(" ");
  const last = values.at(-1);
  return (
    <section className="panel chart">
      <header>
        <div>
          <h3>{title}</h3>
          <p>Latest {values.length} readings</p>
        </div>
        <strong>
          {last
            ? last[metric].toFixed(metric === "request_count" ? 0 : 1) + unit
            : "—"}
        </strong>
      </header>
      {values.length === 0 ? (
        <Empty>Waiting for telemetry…</Empty>
      ) : (
        <svg
          role="img"
          aria-label={title + " time series; red dots indicate anomalies"}
          viewBox="0 0 600 200"
          preserveAspectRatio="none"
        >
          {[0, 0.25, 0.5, 0.75, 1].map((v) => (
            <g key={v}>
              <line
                x1="44"
                x2="580"
                y1={y(v * max)}
                y2={y(v * max)}
                stroke="#243143"
                strokeDasharray="3 5"
              />
              <text x="4" y={y(v * max) + 4}>
                {(v * max).toFixed(0)}
              </text>
            </g>
          ))}
          <polyline
            points={points}
            fill="none"
            stroke={color}
            strokeWidth="2.4"
            strokeLinejoin="round"
            strokeLinecap="round"
          />
          {values.map((v, i) =>
            anomalies.has(v.id) ? (
              <circle
                key={v.id}
                cx={x(i)}
                cy={y(v[metric])}
                r="4"
                fill="#fb7185"
                stroke="#101821"
                strokeWidth="1.5"
              >
                <title>
                  {fmt(v.timestamp)} • anomaly • {v[metric]}
                  {unit}
                </title>
              </circle>
            ) : null,
          )}
          <text x="44" y="191">
            {new Date(values[0].timestamp).toLocaleTimeString()}
          </text>
          <text x="580" y="191" textAnchor="end">
            {new Date(values[values.length - 1].timestamp).toLocaleTimeString()}
          </text>
        </svg>
      )}
    </section>
  );
}
export default function Dashboard() {
  const [token, setToken] = useState("");
  const [draft, setDraft] = useState("");
  const [apps, setApps] = useState<App[]>([]);
  const [selected, setSelected] = useState("");
  const [telemetry, setTelemetry] = useState<Telemetry[]>([]);
  const [predictions, setPredictions] = useState<Prediction[]>([]);
  const [anomalies, setAnomalies] = useState<Anomaly[]>([]);
  const [alerts, setAlerts] = useState<Alert[]>([]);
  const [models, setModels] = useState<Model[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const [updated, setUpdated] = useState<Date | null>(null);
  const [filter, setFilter] = useState("all");
  const [tab, setTab] = useState("overview");
  const [busy, setBusy] = useState<number | null>(null);
  const [newName, setNewName] = useState("");
  const [adding, setAdding] = useState(false);

  async function signIn(e: FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError("");
    try {
      const a = await api<App[]>(draft, "applications");
      setToken(draft);
      setDraft("");
      setApps(a || []);
      setSelected(a?.[0]?.id ?? "");
      setUpdated(null);
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setLoading(false);
    }
  }
  const current = useRef({ token, selected });
  current.current = { token, selected };
  const signOut = useCallback(() => {
    setToken("");
    setApps([]);
    setSelected("");
    setTelemetry([]);
    setPredictions([]);
    setAnomalies([]);
    setAlerts([]);
    setModels([]);
    setUpdated(null);
    setError("");
    setRefreshing(false);
  }, []);
  const refresh = useCallback(
    async (signal?: { cancelled: boolean }) => {
      if (!token || !selected) return;
      setRefreshing(true);
      try {
        const prefix = "applications/" + selected + "/";
        const [t, p, a, l, m] = await Promise.all([
          api<Telemetry[]>(token, prefix + "telemetry?limit=120"),
          api<Prediction[]>(token, prefix + "predictions?limit=120"),
          api<Anomaly[]>(token, prefix + "anomalies?limit=100"),
          api<Alert[]>(token, prefix + "alerts?limit=100"),
          api<Model[]>(token, prefix + "models"),
        ]);
        if (
          signal?.cancelled ||
          current.current.token !== token ||
          current.current.selected !== selected
        )
          return;
        setTelemetry(t ?? []);
        setPredictions(p ?? []);
        setAnomalies(a ?? []);
        setAlerts(l ?? []);
        setModels(m ?? []);
        setUpdated(new Date());
        setError("");
      } catch (e) {
        if (
          signal?.cancelled ||
          current.current.token !== token ||
          current.current.selected !== selected
        )
          return;
        if (e instanceof ApiError && e.status === 401) {
          signOut();
          setError("Session expired. Enter your admin token again.");
        } else {
          setError((e as Error).message);
        }
      } finally {
        if (
          !signal?.cancelled &&
          current.current.token === token &&
          current.current.selected === selected
        )
          setRefreshing(false);
      }
    },
    [token, selected, signOut],
  );
  useEffect(() => {
    const s = { cancelled: false };
    setTelemetry([]);
    setPredictions([]);
    setAnomalies([]);
    setAlerts([]);
    setModels([]);
    setUpdated(null);
    void refresh(s);
    const timer = setInterval(() => void refresh(s), 10000);
    return () => {
      s.cancelled = true;
      clearInterval(timer);
    };
  }, [refresh]);
  const transition = async (a: Alert, status: "acknowledged" | "resolved") => {
    setBusy(a.id);
    setError("");
    try {
      const changed = await api<Alert>(token, "alerts/" + a.id, "PATCH", {
        status,
      });
      setAlerts((old) => old.map((v) => (v.id === a.id ? changed : v)));
      await refresh();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(null);
    }
  };
  async function addApp(e: FormEvent) {
    e.preventDefault();
    setAdding(true);
    setError("");
    try {
      const app = await api<App>(token, "applications", "POST", {
        name: newName.trim(),
      });
      setApps((old) => [...old, app]);
      setSelected(app.id);
      setNewName("");
      setTab("overview");
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setAdding(false);
    }
  }

  const app = apps.find((a) => a.id === selected);
  const latest = telemetry[0];
  const activeModel = models.find((m) => m.is_active);
  const open = alerts.filter((a) => a.status !== "resolved");
  const flagged = useMemo(
    () =>
      new Set(
        predictions
          .filter((p) => p.status === "anomaly")
          .map((p) => p.telemetry_id),
      ),
    [predictions],
  );
  const recentFailures = predictions.filter(
    (p) => p.status === "failed" || p.status === "skipped",
  ).length;
  const shownAlerts = alerts.filter(
    (a) => filter === "all" || a.status === filter,
  );
  if (!token)
    return (
      <main className="login">
        <div className="login-card">
          <div className="brand">
            <span className="mark">S</span>
            <span>
              SENTINEL<span className="subbrand"> / OBSERVABILITY</span>
            </span>
          </div>
          <div className="eyebrow">OPERATIONAL INTELLIGENCE</div>
          <h1>
            See what your
            <br />
            systems are doing.
          </h1>
          <p className="muted">
            Sign in with the administrator token from your local Sentinel .env
            file.
          </p>
          <form onSubmit={signIn}>
            <label htmlFor="token">Administrator token</label>
            <input
              autoFocus
              id="token"
              type="password"
              autoComplete="off"
              value={draft}
              onChange={(e) => setDraft(e.target.value)}
              placeholder="Enter admin token"
              required
            />
            <button className="primary" disabled={loading}>
              {loading ? "Connecting…" : "Access dashboard"}
            </button>
          </form>
          {error && (
            <div className="error" role="alert">
              {error}
            </div>
          )}
          <p className="footnote">
            Single-company workspace · Local-first · Token never stored
          </p>
        </div>
      </main>
    );

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <span className="mark">S</span>
          <span>
            SENTINEL<span className="side-sub">OBSERVABILITY</span>
          </span>
        </div>
        <div className="sidebar-group">
          <p>WORKSPACE</p>
          <button
            className={tab === "overview" ? "nav active" : "nav"}
            onClick={() => setTab("overview")}
          >
            ◈ <span>Overview</span>
          </button>
          <button
            className={tab === "incidents" ? "nav active" : "nav"}
            onClick={() => setTab("incidents")}
          >
            ◉ <span>Incidents</span>
            <span className="count">{open.length || ""}</span>
          </button>
          <button
            className={tab === "models" ? "nav active" : "nav"}
            onClick={() => setTab("models")}
          >
            ◇ <span>Model registry</span>
          </button>
        </div>
        <div className="sidebar-group">
          <p>APPLICATIONS</p>
          {apps.map((a) => (
            <button
              key={a.id}
              className={selected === a.id ? "nav app active" : "nav app"}
              onClick={() => setSelected(a.id)}
            >
              <span className={a.is_active ? "dot green" : "dot"} />
              <span>{a.name}</span>
            </button>
          ))}
          <form onSubmit={addApp}>
            <label className="sr-only" htmlFor="app-name">
              New application name
            </label>
            <div className="add-app">
              <input
                id="app-name"
                value={newName}
                onChange={(e) => setNewName(e.target.value)}
                placeholder="Register application"
                maxLength={100}
                required
              />
              <button
                title="Register application"
                aria-label="Register application"
                disabled={adding || !newName.trim()}
              >
                +
              </button>
            </div>
          </form>
        </div>
        <div className="sidebar-footer">
          <span className="dot green" /> <span>Local workspace</span>
          <button onClick={signOut}>Sign out</button>
        </div>
      </aside>
      <main className="main">
        <div className="topbar">
          <div className="breadcrumbs">
            Workspace <span>/</span> {label(tab)}
          </div>
          <div className="top-actions">
            <span className="live">
              <i /> {refreshing ? "Syncing" : "Auto-refresh · 10s"}
            </span>
            <button
              aria-label="Refresh data"
              onClick={() => void refresh()}
              disabled={refreshing}
            >
              ↻ Refresh
            </button>
          </div>
        </div>
        {error && (
          <div className="error" role="alert">
            {error}{" "}
            <button onClick={() => setError("")} aria-label="Dismiss error">
              ×
            </button>
          </div>
        )}
        <div className="hero">
          <div>
            <div className="eyebrow">APPLICATION MONITORING</div>
            <h1>{app?.name ?? "No application selected"}</h1>
            <p>
              {app?.description ??
                "Select or register an application to begin monitoring."}
            </p>
          </div>
          <div className="hero-meta">
            {app && <Badge status={app.is_active ? "active" : "inactive"} />}
            <small>
              {updated
                ? "Updated " + updated.toLocaleTimeString()
                : "Waiting for data"}
            </small>
          </div>
        </div>
        {!app ? (
          <Empty>
            Register an application in the sidebar, or run the demo bootstrap
            service.
          </Empty>
        ) : tab === "overview" ? (
          <>
            <div className="stats">
              <Stat
                name="Response time"
                value={
                  latest ? latest.response_time_ms.toFixed(1) + " ms" : "—"
                }
                detail="Most recent reading"
              />
              <Stat
                name="Requests"
                value={latest ? latest.request_count.toLocaleString() : "—"}
                detail={
                  latest && latest.request_count
                    ? pct((100 * latest.error_count) / latest.request_count) +
                      " error rate"
                    : "Most recent reading"
                }
              />
              <Stat
                name="Open incidents"
                value={String(open.length)}
                detail={
                  open.some((a) => a.status === "open")
                    ? "Needs attention"
                    : "Active alerts"
                }
              />
              <Stat
                name="Inference"
                value={activeModel ? "v" + activeModel.version : "No model"}
                detail={
                  recentFailures
                    ? recentFailures + " failed or skipped in window"
                    : "Isolation Forest"
                }
              />
            </div>
            <div className="chart-grid">
              <Chart
                rows={telemetry}
                anomalies={flagged}
                metric="response_time_ms"
                title="Response latency"
                unit=" ms"
                color="#4dd4b4"
              />
              <Chart
                rows={telemetry}
                anomalies={flagged}
                metric="request_count"
                title="Request volume"
                unit=""
                color="#86a8ff"
              />
              <Chart
                rows={telemetry}
                anomalies={flagged}
                metric="cpu_usage"
                title="CPU utilization"
                unit="%"
                color="#f3bd79"
              />
              <Chart
                rows={telemetry}
                anomalies={flagged}
                metric="memory_usage"
                title="Memory utilization"
                unit="%"
                color="#bca6ff"
              />
            </div>
            <section className="panel">
              <header>
                <div>
                  <h3>Recent telemetry</h3>
                  <p>Latest predictions matched to raw readings</p>
                </div>
                <span className="tag">{telemetry.length} readings</span>
              </header>
              {telemetry.length === 0 ? (
                <Empty>Start the simulator or send telemetry to the API.</Empty>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Time</th>
                        <th>Latency</th>
                        <th>Requests</th>
                        <th>Errors</th>
                        <th>Inference</th>
                      </tr>
                    </thead>
                    <tbody>
                      {telemetry.slice(0, 12).map((t) => {
                        const p = predictions.find(
                          (p) => p.telemetry_id === t.id,
                        );
                        return (
                          <tr key={t.id}>
                            <td>{fmt(t.timestamp)}</td>
                            <td>{t.response_time_ms.toFixed(1)} ms</td>
                            <td>{t.request_count}</td>
                            <td>{t.error_count}</td>
                            <td>
                              {p ? (
                                <Badge status={p.status} />
                              ) : (
                                <span className="muted">Unknown</span>
                              )}
                            </td>
                          </tr>
                        );
                      })}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          </>
        ) : tab === "incidents" ? (
          <>
            <section className="panel">
              <header>
                <div>
                  <h3>Alert history</h3>
                  <p>Review, acknowledge, or resolve incidents.</p>
                </div>
                <label className="filter">
                  Status{" "}
                  <select
                    value={filter}
                    onChange={(e) => setFilter(e.target.value)}
                  >
                    <option value="all">All</option>
                    <option value="open">Open</option>
                    <option value="acknowledged">Acknowledged</option>
                    <option value="resolved">Resolved</option>
                  </select>
                </label>
              </header>
              {shownAlerts.length === 0 ? (
                <Empty>No alerts match this filter.</Empty>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>Incident</th>
                        <th>Severity</th>
                        <th>Status</th>
                        <th>Created</th>
                        <th>Actions</th>
                      </tr>
                    </thead>
                    <tbody>
                      {shownAlerts.map((a) => (
                        <tr key={a.id}>
                          <td>
                            <strong>
                              #{a.id} · {a.message}
                            </strong>
                          </td>
                          <td>
                            <Badge status={a.severity} />
                          </td>
                          <td>
                            <Badge status={a.status} />
                          </td>
                          <td>{fmt(a.created_at)}</td>
                          <td>
                            <div className="actions">
                              {a.status === "open" && (
                                <button
                                  disabled={busy === a.id}
                                  onClick={() =>
                                    void transition(a, "acknowledged")
                                  }
                                >
                                  Acknowledge
                                </button>
                              )}
                              {a.status !== "resolved" && (
                                <button
                                  disabled={busy === a.id}
                                  onClick={() => void transition(a, "resolved")}
                                >
                                  Resolve
                                </button>
                              )}
                              {a.status === "resolved" && "—"}
                            </div>
                          </td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
            <section className="panel">
              <header>
                <div>
                  <h3>Anomaly history</h3>
                  <p>Negative Isolation Forest scores indicate outliers.</p>
                </div>
                <span className="tag">{anomalies.length} events</span>
              </header>
              {anomalies.length === 0 ? (
                <Empty>No detected anomalies yet.</Empty>
              ) : (
                <div className="table-wrap">
                  <table>
                    <thead>
                      <tr>
                        <th>ID</th>
                        <th>Observed</th>
                        <th>Score</th>
                        <th>Telemetry</th>
                      </tr>
                    </thead>
                    <tbody>
                      {anomalies.map((a) => (
                        <tr key={a.id}>
                          <td>#{a.id}</td>
                          <td>{fmt(a.observed_at)}</td>
                          <td className="rose">{a.anomaly_score.toFixed(5)}</td>
                          <td>{a.telemetry_id ?? "Expired"}</td>
                        </tr>
                      ))}
                    </tbody>
                  </table>
                </div>
              )}
            </section>
          </>
        ) : (
          <section className="panel">
            <header>
              <div>
                <h3>Registered models</h3>
                <p>
                  Per-application immutable versions. Synthetic metrics are not
                  production validation.
                </p>
              </div>
              <span className="tag">{models.length} versions</span>
            </header>
            {models.length === 0 ? (
              <Empty>
                No trained model registered. Run bootstrap to train the demo
                model.
              </Empty>
            ) : (
              <div className="table-wrap">
                <table>
                  <thead>
                    <tr>
                      <th>Version</th>
                      <th>Algorithm</th>
                      <th>Training rows</th>
                      <th>Synthetic accuracy</th>
                      <th>Active</th>
                    </tr>
                  </thead>
                  <tbody>
                    {models.map((m) => (
                      <tr key={m.version}>
                        <td>v{m.version}</td>
                        <td>{m.algorithm.replaceAll("_", " ")}</td>
                        <td>{m.training_sample_count.toLocaleString()}</td>
                        <td>
                          {m.evaluation_metrics?.accuracy !== undefined
                            ? pct(m.evaluation_metrics.accuracy * 100)
                            : "—"}
                        </td>
                        <td>
                          <Badge status={m.is_active ? "active" : "inactive"} />
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}
          </section>
        )}
        <footer>
          Sentinel v0.1 · Synthetic demo data is not validated production
          performance.
        </footer>
      </main>
    </div>
  );
}
