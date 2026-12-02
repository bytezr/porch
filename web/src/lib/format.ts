export function bytes(value: number, decimals = 1): string {
  if (!Number.isFinite(value) || value <= 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB'];
  const index = Math.min(Math.floor(Math.log(value) / Math.log(1024)), units.length - 1);
  return `${(value / 1024 ** index).toFixed(index === 0 ? 0 : decimals)} ${units[index]}`;
}
export function uptime(seconds: number): string {
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  return days > 0 ? `${days} 天 ${hours} 小时` : hours > 0 ? `${hours} 小时 ${minutes} 分钟` : `${minutes} 分钟`;
}
export function percent(value: number): string { return Math.min(100, Math.max(0, value)).toFixed(1); }
export function serviceHost(url: string): string {
  try { const parsed = new URL(url); return parsed.host; } catch { return url; }
}
export function validServiceURL(value: string): boolean {
  try { const url = new URL(value); return ['http:', 'https:', 'smb:'].includes(url.protocol) && !!url.hostname && !url.username && !url.password; } catch { return false; }
}
