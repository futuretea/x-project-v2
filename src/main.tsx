import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import App from "./app";
import "./globals.css";
import { appendAuthToken, getApiBase, initTauriConfig } from "@/lib/api-config";

const root = document.getElementById("root");
if (!root) {
	throw new Error("Root element not found");
}

// Health check with retry logic
async function waitForBackend(maxRetries = 30, delayMs = 500): Promise<void> {
	let lastError: Error | null = null;
	const baseUrl = getApiBase().replace("/api", "");
	const healthUrl = appendAuthToken(`${baseUrl}/health`);

	for (let i = 0; i < maxRetries; i++) {
		try {
			const resp = await fetch(healthUrl);
			if (resp.ok) return;
		} catch (error) {
			lastError = error as Error;
			if (i < maxRetries - 1) {
				await new Promise((r) => setTimeout(r, delayMs));
			}
		}
	}

	throw new Error(
		`Backend health check failed after ${maxRetries} attempts: ${lastError?.message || "Unknown error"}`,
	);
}

// Initialize Tauri config and wait for backend before rendering
async function initializeApp() {
	if (!root) {
		throw new Error("Root element not found");
	}

	try {
		// Step 1: Initialize Tauri config (if in Tauri mode)
		await initTauriConfig();

		// Step 2: Wait for backend to be ready
		await waitForBackend();

		// Step 3: Remove loading screen
		const loadingScreen = document.getElementById("loading-screen");
		if (loadingScreen) {
			loadingScreen.remove();
		}

		// Step 4: Render app
		createRoot(root).render(
			<StrictMode>
				<App />
			</StrictMode>,
		);
	} catch (error) {
		console.error("Failed to initialize app:", error);
		const loadingScreen = document.getElementById("loading-screen");
		if (!loadingScreen) return;

		const message = error instanceof Error ? error.message : String(error);
		loadingScreen.innerHTML = `
			<div style="display:flex;flex-direction:column;align-items:center;gap:16px;color:#ef4444;text-align:center;padding:32px">
				<div style="font-size:24px;font-weight:600">Failed to connect to backend</div>
				<div style="font-size:14px;opacity:0.8;max-width:500px">${message}</div>
				<button onclick="location.reload()" style="margin-top:16px;padding:8px 16px;background:#ef4444;color:white;border:none;border-radius:6px;cursor:pointer;font-size:14px;font-weight:500">Retry</button>
			</div>
		`;
	}
}

initializeApp();
