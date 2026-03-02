#!/usr/bin/env node
/**
 * Generate Todo app icons from SVG
 * Uses @resvg/resvg-js to render SVG to PNG
 */

import { mkdirSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { Resvg } from "@resvg/resvg-js";

const __dirname = dirname(fileURLToPath(import.meta.url));
const iconsDir = join(__dirname, "..", "src-tauri", "icons");

// Ensure icons directory exists
mkdirSync(iconsDir, { recursive: true });

// Todo list SVG icon (Lucide-style, no emoji)
const svgIcon = `
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="512" height="512">
  <!-- Background -->
  <rect width="24" height="24" rx="4" fill="#3b82f6"/>

  <!-- Checkbox with checkmark -->
  <rect x="4" y="5" width="6" height="6" rx="1" fill="white"/>
  <path d="M5.5 8 L7 9.5 L10.5 6" stroke="#3b82f6" stroke-width="1.5" fill="none" stroke-linecap="round" stroke-linejoin="round"/>

  <!-- List lines -->
  <line x1="12" y1="7" x2="20" y2="7" stroke="white" stroke-width="1.5" stroke-linecap="round" opacity="0.9"/>
  <line x1="12" y1="11" x2="20" y2="11" stroke="white" stroke-width="1.5" stroke-linecap="round" opacity="0.6"/>
  <line x1="4" y1="15" x2="20" y2="15" stroke="white" stroke-width="1.5" stroke-linecap="round" opacity="0.6"/>
  <line x1="4" y1="19" x2="20" y2="19" stroke="white" stroke-width="1.5" stroke-linecap="round" opacity="0.6"/>
</svg>
`.trim();

// Tray icon (simpler, monochrome-friendly)
const traySvg = `
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" width="64" height="64">
  <rect x="3" y="4" width="7" height="7" rx="1.5" fill="currentColor"/>
  <path d="M4.5 7.5 L6 9 L9 5.5" stroke="white" stroke-width="1.5" fill="none" stroke-linecap="round" stroke-linejoin="round"/>
  <line x1="12" y1="6.5" x2="21" y2="6.5" stroke="currentColor" stroke-width="2" stroke-linecap="round"/>
  <line x1="12" y1="10.5" x2="21" y2="10.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" opacity="0.6"/>
  <line x1="3" y1="15.5" x2="21" y2="15.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" opacity="0.6"/>
  <line x1="3" y1="19.5" x2="21" y2="19.5" stroke="currentColor" stroke-width="2" stroke-linecap="round" opacity="0.6"/>
</svg>
`.trim();

const sizes = [
	{ name: "icon.png", size: 512 },
	{ name: "32x32.png", size: 32 },
	{ name: "128x128.png", size: 128 },
	{ name: "128x128@2x.png", size: 256 },
];

async function generatePng(svg, size, outputPath) {
	const resvg = new Resvg(svg, {
		fitTo: { mode: "width", value: size },
	});
	const pngData = resvg.render();
	writeFileSync(outputPath, pngData.asPng());
	console.log(`Generated: ${outputPath}`);
}

async function main() {
	console.log("Generating Todo app icons...");

	// Generate main icons
	for (const { name, size } of sizes) {
		await generatePng(svgIcon, size, join(iconsDir, name));
	}

	// Generate tray icon
	await generatePng(traySvg, 64, join(iconsDir, "tray-icon@2x.png"));

	console.log("Icons generated successfully!");
}

main().catch(console.error);
