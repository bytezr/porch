export interface System {
  hostname: string;
  os: string;
  platform: string;
  platform_version: string;
  kernel_version: string;
  arch: string;
  cpu_model: string;
  logical_cores: number;
  physical_cores: number;
  boot_time: number;
  version: string;
  site: { title: string; subtitle: string };
  interval_seconds: number;
  history_minutes: number;
  smart_enabled: boolean;
  docker_enabled: boolean;
}
export interface Service {
  id: string;
  name: string;
  description: string;
  url: string;
  icon: string;
  category: string;
  color: string;
  status: 'online' | 'offline' | 'unknown';
  latency_ms: number | null;
  checked_at: string | null;
  local?: boolean;
}
export interface Volume {
  name: string;
  path: string;
  device: string;
  kind: string;
  filesystem: string;
  total: number;
  used: number;
  free: number;
  usage: number;
  error?: string;
}
export interface DiskHealth {
  name: string;
  model: string;
  healthy: boolean | null;
  temperature: number | null;
  percentage_used: number | null;
  power_on_hours: number | null;
  media_errors: number | null;
  collected_at: string;
  stale: boolean;
  error?: string;
}
export interface Snapshot {
  timestamp: string;
  uptime: number;
  cpu: { available: boolean; usage: number; per_core: number[]; temperature: number | null; frequency_mhz: number };
  memory: { available: boolean; total: number; used: number; free: number; cached: number; usage: number; swap_total: number; swap_used: number };
  storage: Volume[];
  disks: DiskHealth[];
  network: {
    available: boolean;
    rx_rate: number;
    tx_rate: number;
    rx_bytes: number;
    tx_bytes: number;
    interfaces: { name: string; ip: string; mac: string; up: boolean; rx_bytes: number; tx_bytes: number }[];
  };
  processes: { pid: number; name: string; cpu: number; memory: number }[];
  containers: { id: string; name: string; image: string; state: string; status: string }[];
  services: Service[];
  io_read: number;
  io_write: number;
  warnings: string[];
}
export interface Point {
  timestamp: string;
  cpu: number;
  memory: number;
  rx: number;
  tx: number;
  io_read: number;
  io_write: number;
}
export type Theme = 'light' | 'dark' | 'system';
export type View = 'overview' | 'services' | 'storage' | 'system';
