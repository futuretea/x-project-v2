import path from "node:path";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
	plugins: [
		react({
			babel: {
				plugins: [["babel-plugin-react-compiler", {}]],
			},
		}),
	],
	resolve: {
		alias: {
			"@": path.resolve(__dirname, "./"),
		},
	},
	server: {
		port: 3000,
		strictPort: true,
		proxy: {
			"/api": {
				target: "http://localhost:8080",
				changeOrigin: true,
			},
			"/health": {
				target: "http://localhost:8080",
				changeOrigin: true,
			},
		},
	},
	// Tauri expects a fixed port for preview
	preview: {
		port: 3000,
		strictPort: true,
	},
	build: {
		outDir: "dist",
		emptyOutDir: true,
		// Optimize chunks for better caching and loading
		rollupOptions: {
			output: {
				manualChunks: {
					// Radix UI primitives - commonly used across the app
					"ui-primitives": [
						"@radix-ui/react-checkbox",
						"@radix-ui/react-dialog",
						"@radix-ui/react-dropdown-menu",
						"@radix-ui/react-popover",
						"@radix-ui/react-scroll-area",
						"@radix-ui/react-separator",
						"@radix-ui/react-slot",
						"@radix-ui/react-tooltip",
					],
					// Tauri APIs - platform-specific code
					tauri: [
						"@tauri-apps/api",
						"@tauri-apps/plugin-opener",
						"@tauri-apps/plugin-os",
						"@tauri-apps/plugin-process",
						"@tauri-apps/plugin-shell",
					],
					// Utility libraries
					utils: ["class-variance-authority", "clsx", "tailwind-merge", "date-fns"],
					// Icons - large icon library
					icons: ["lucide-react"],
					// Data fetching
					"data-fetch": ["swr"],
				},
			},
		},
		// Increase chunk size warning limit (main bundle with React 19, etc.)
		chunkSizeWarningLimit: 1000,
	},
	// Optimize dependencies for dev mode
	optimizeDeps: {
		exclude: ["@tauri-apps/api", "@tauri-apps/plugin-shell"],
	},
	// Clear screen disabled for better logging during dev
	clearScreen: false,
});
