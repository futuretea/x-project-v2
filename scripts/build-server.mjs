#!/usr/bin/env node
/**
 * Build xproject-server sidecar binary for Tauri
 * Outputs to src-tauri/binaries/xproject-server-{target-triple}
 */

import { spawn } from "node:child_process";
import { existsSync, mkdirSync, renameSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = dirname(fileURLToPath(import.meta.url));
const rootDir = join(__dirname, "..");
const tauriDir = join(rootDir, "src-tauri");
const binariesDir = join(tauriDir, "binaries");

// Ensure binaries directory exists
if (!existsSync(binariesDir)) {
	mkdirSync(binariesDir, { recursive: true });
}

// Map Tauri target triple to Go target
const GO_TARGETS = {
	"x86_64-apple-darwin": { goos: "darwin", goarch: "amd64", ext: "" },
	"aarch64-apple-darwin": { goos: "darwin", goarch: "arm64", ext: "" },
	"x86_64-pc-windows-msvc": { goos: "windows", goarch: "amd64", ext: ".exe" },
	"aarch64-pc-windows-msvc": { goos: "windows", goarch: "arm64", ext: ".exe" },
	"x86_64-unknown-linux-gnu": { goos: "linux", goarch: "amd64", ext: "" },
	"aarch64-unknown-linux-gnu": { goos: "linux", goarch: "arm64", ext: "" },
};

// Determine target triple
const targetTriple = process.env.TAURI_TARGET_TRIPLE || getDefaultTargetTriple();

function getDefaultTargetTriple() {
	const platform = process.platform;
	const arch = process.arch;

	const mapping = {
		"darwin-x64": "x86_64-apple-darwin",
		"darwin-arm64": "aarch64-apple-darwin",
		"win32-x64": "x86_64-pc-windows-msvc",
		"linux-x64": "x86_64-unknown-linux-gnu",
	};

	const key = `${platform}-${arch}`;
	return mapping[key] || "x86_64-unknown-linux-gnu";
}

async function build() {
	const target = GO_TARGETS[targetTriple];
	if (!target) {
		console.error(`Unsupported target: ${targetTriple}`);
		process.exit(1);
	}

	const binaryName = `xproject-server${target.ext}`;
	const outputName = `xproject-server-${targetTriple}${target.ext}`;
	const outputPath = join(binariesDir, outputName);

	console.log(`Building for ${targetTriple}...`);
	console.log(`  GOOS=${target.goos}, GOARCH=${target.goarch}`);
	console.log("  CGO_ENABLED=0 (pure Go build)");

	const env = {
		...process.env,
		GOOS: target.goos,
		GOARCH: target.goarch,
		CGO_ENABLED: "0",
	};

	const goBuild = spawn(
		"go",
		["build", "-ldflags", "-s -w", "-o", outputPath, "./cmd/server/main.go"],
		{
			cwd: join(rootDir, "server"),
			env,
			stdio: "inherit",
		},
	);

	return new Promise((resolve, reject) => {
		goBuild.on("close", (code) => {
			if (code === 0) {
				console.log(`✓ Built: ${outputPath}`);
				resolve();
			} else {
				reject(new Error(`Go build failed with code ${code}`));
			}
		});
	});
}

build().catch((err) => {
	console.error("Build failed:", err.message);
	process.exit(1);
});
