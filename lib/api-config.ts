/// <reference types="vite/client" />

// Cached Tauri server config (populated on first use)
let tauriServerConfig: { port: number; secret: string } | null = null;
let tauriInitialized = false;

/**
 * Initialize Tauri server config (port and secret).
 * Call this early in app startup when running in Tauri.
 */
export async function initTauriConfig(): Promise<void> {
	if (!isTauri()) {
		tauriInitialized = true;
		return;
	}

	const { invoke } = await import("@tauri-apps/api/core");
	const [port, secret] = await Promise.all([
		invoke<number>("get_server_port"),
		invoke<string>("get_server_secret"),
	]);
	tauriInitialized = true;
	tauriServerConfig = { port, secret };
}

/**
 * Get cached Tauri server config. Returns null if not in Tauri or not initialized.
 */
export function getTauriServerConfig() {
	return tauriServerConfig;
}

export function isTauri() {
	return (
		tauriServerConfig !== null || (typeof window !== "undefined" && "__TAURI_INTERNALS__" in window)
	);
}

/**
 * Get the Tauri auth token if in Tauri mode, otherwise null.
 */
export function getTauriToken(): string | null {
	return tauriServerConfig?.secret ?? null;
}

/**
 * Append the Tauri auth token to a URL as query parameter.
 * This is more reliable than headers in Tauri WebView due to CORS restrictions.
 */
export function appendAuthToken(url: string): string {
	const token = getTauriToken();
	if (!token) return url;
	const separator = url.includes("?") ? "&" : "?";
	return `${url}${separator}token=${encodeURIComponent(token)}`;
}

/**
 * Get the backend API base URL.
 * - In Tauri: connects directly to Go server on dynamic port
 * - Otherwise: uses VITE_API_URL or /api
 */
export function getApiBase(): string {
	// Server-side rendering
	if (typeof window === "undefined") {
		return "/api";
	}

	// Tauri mode with initialized config
	if (tauriServerConfig) {
		return `http://localhost:${tauriServerConfig.port}/api`;
	}

	// Tauri mode without initialization
	if (!tauriInitialized && isTauri()) {
		throw new Error("Tauri not initialized, must call initTauriConfig() first");
	}

	// Browser mode: use environment variable or default
	return import.meta.env?.VITE_API_URL || "/api";
}
