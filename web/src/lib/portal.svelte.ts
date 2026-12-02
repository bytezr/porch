import type { Point, Service, Snapshot, System, Theme } from './types';
import { validServiceURL } from './format';

export const portal = $state({
  system: null as System | null,
  snapshot: null as Snapshot | null,
  history: [] as Point[],
  connection: 'connecting' as 'connecting' | 'live' | 'reconnecting' | 'offline',
  error: '',
  theme: 'light' as Theme,
  compact: false,
  bookmarks: [] as Service[],
});

function save(key: string, value: unknown) {
  try { localStorage.setItem(key, JSON.stringify(value)); return true; } catch { return false; }
}
export function setTheme(theme: Theme) { portal.theme = theme; save('porch:theme', theme); }
export function setCompact(value: boolean) { portal.compact = value; save('porch:compact', value); }
export function addBookmark(service: Service) {
  const next = [...portal.bookmarks, service];
  if (!save('porch:bookmarks', next)) throw new Error('浏览器存储不可用，无法保存书签。');
  portal.bookmarks = next;
}
export function removeBookmark(id: string) {
  const next = portal.bookmarks.filter(s => s.id !== id);
  if (!save('porch:bookmarks', next)) throw new Error('浏览器存储不可用，无法删除书签。');
  portal.bookmarks = next;
}

export function connect(): () => void {
  try {
    const theme = JSON.parse(localStorage.getItem('porch:theme') ?? '"light"');
    if (['light', 'dark', 'system'].includes(theme)) portal.theme = theme;
    portal.compact = JSON.parse(localStorage.getItem('porch:compact') ?? 'false') === true;
    const saved: unknown = JSON.parse(localStorage.getItem('porch:bookmarks') ?? '[]');
    if (Array.isArray(saved)) portal.bookmarks = saved.filter((s): s is Service => typeof s === 'object' && s !== null && typeof s.id === 'string' && typeof s.name === 'string' && typeof s.url === 'string' && validServiceURL(s.url)).map(s => ({ ...s, local: true, status: 'unknown', checked_at: null, latency_ms: null }));
  } catch { /* Corrupted or unavailable browser storage should not prevent loading. */ }
  let disposed = false;
  let source: EventSource | null = null;
  let retry: ReturnType<typeof setTimeout> | undefined;
  let lastEvent = Date.now();
  const abort = new AbortController();

  async function json<T>(url: string): Promise<T> {
    const response = await fetch(url, { signal: abort.signal });
    if (!response.ok) throw new Error(`服务器返回 ${response.status}`);
    return response.json();
  }
  function receive(snapshot: Snapshot) {
    if (portal.snapshot && Date.parse(snapshot.timestamp) < Date.parse(portal.snapshot.timestamp)) return;
    portal.snapshot = snapshot;
    portal.connection = 'live';
    portal.error = '';
    lastEvent = Date.now();
    const point: Point = { timestamp: snapshot.timestamp, cpu: snapshot.cpu.usage, memory: snapshot.memory.usage, rx: snapshot.network.rx_rate, tx: snapshot.network.tx_rate, io_read: snapshot.io_read, io_write: snapshot.io_write };
    const existing = portal.history;
    if (existing.at(-1)?.timestamp !== point.timestamp) {
      const cutoff = Date.now() - (portal.system?.history_minutes ?? 15) * 60000;
      portal.history = [...existing.filter(p => Date.parse(p.timestamp) >= cutoff), point];
    }
  }
  async function start() {
    try {
      const [system, snapshot, history] = await Promise.all([
        json<System>('/api/v1/system'), json<Snapshot>('/api/v1/metrics'), json<Point[]>('/api/v1/metrics/history'),
      ]);
      if (disposed) return;
      portal.system = system;
      portal.history = history;
      receive(snapshot);
      source = new EventSource('/api/v1/metrics/stream');
      source.addEventListener('metrics', (event: MessageEvent<string>) => {
        try { receive(JSON.parse(event.data)); } catch { portal.error = '收到的数据格式无效'; }
      });
      source.onerror = () => {
        if (disposed) return;
        portal.connection = 'reconnecting';
        portal.error = '实时连接中断，正在自动重连。';
      };
    } catch (error) {
      if (disposed) return;
      portal.connection = 'offline';
      portal.error = error instanceof Error ? error.message : '无法连接服务器';
      retry = setTimeout(start, 4000);
    }
  }
  void start();
  const watchdog = setInterval(() => {
    if (portal.connection === 'live' && Date.now() - lastEvent > Math.max(10000, (portal.system?.interval_seconds ?? 1) * 4000)) {
      portal.connection = 'reconnecting';
      portal.error = '指标已过期，正在等待服务器恢复。';
    }
  }, 3000);
  return () => { disposed = true; abort.abort(); source?.close(); clearTimeout(retry); clearInterval(watchdog); };
}
