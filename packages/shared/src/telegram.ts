// Thin wrapper over the Telegram Mini App WebApp global
// (https://core.telegram.org/bots/webapps). No external dependency — uses
// window.Telegram.WebApp when running inside Telegram, and degrades to a dev
// stub in a normal browser.

export interface TgWebAppUser {
  id: number;
  first_name?: string;
  last_name?: string;
  username?: string;
  language_code?: string;
  photo_url?: string;
}

interface TelegramWebApp {
  initData: string;
  initDataUnsafe: { user?: TgWebAppUser };
  colorScheme: "light" | "dark";
  themeParams: Record<string, string>;
  ready: () => void;
  expand: () => void;
  openLink: (url: string) => void;
  openTelegramLink: (url: string) => void;
  HapticFeedback?: { impactOccurred: (s: string) => void };
  MainButton: {
    setText: (t: string) => void;
    show: () => void;
    hide: () => void;
    onClick: (cb: () => void) => void;
    offClick: (cb: () => void) => void;
    enable: () => void;
    disable: () => void;
  };
}

declare global {
  interface Window {
    Telegram?: { WebApp?: TelegramWebApp };
  }
}

export function getWebApp(): TelegramWebApp | null {
  if (typeof window === "undefined") return null;
  return window.Telegram?.WebApp ?? null;
}

export function tgReady() {
  const wa = getWebApp();
  if (wa) {
    wa.ready();
    wa.expand();
  }
}

/**
 * Returns the signed initData string to send to the backend. In a real
 * Telegram client this is cryptographically signed. In a plain browser (dev)
 * we synthesise an unsigned string so the backend's dev fallback accepts it.
 */
export function getInitData(devUserId = 777, devName = "Dev User"): string {
  const wa = getWebApp();
  if (wa && wa.initData) return wa.initData;
  // Dev fallback — unsigned; backend accepts only when bot token is unset.
  const user = encodeURIComponent(
    JSON.stringify({ id: devUserId, first_name: devName })
  );
  return `user=${user}&auth_date=${Math.floor(Date.now() / 1000)}`;
}

export function getTgUser(): TgWebAppUser | null {
  return getWebApp()?.initDataUnsafe?.user ?? null;
}

export function isDark(): boolean {
  return getWebApp()?.colorScheme === "dark";
}
