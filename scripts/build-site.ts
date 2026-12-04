import { cpSync, existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";

const root = resolve(dirname(import.meta.path), "..");
const siteSrc = join(root, "site");
const siteDist = join(siteSrc, "dist");
const releasePath = join(root, "windows", "release.json");

const release = JSON.parse(readFileSync(releasePath, "utf8")) as { version?: string };
if (!release.version || !/^\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?$/.test(release.version)) {
  throw new Error(`Invalid version in ${releasePath}`);
}
const version = release.version;

rmSync(siteDist, { recursive: true, force: true });
mkdirSync(siteDist, { recursive: true });

const staticFiles = [
  "styles.css",
  "app.js",
  "index.html",
  join("zh", "index.html"),
];

for (const rel of staticFiles) {
  const src = join(siteSrc, rel);
  const dest = join(siteDist, rel);
  mkdirSync(dirname(dest), { recursive: true });
  if (rel.endsWith(".html")) {
    const html = readFileSync(src, "utf8").replaceAll("{{VERSION}}", version);
    writeFileSync(dest, html, "utf8");
  } else {
    cpSync(src, dest);
  }
}

// Copy branding and favicons without duplicating binaries in git.
const brandingDest = join(siteDist, "assets", "branding");
mkdirSync(brandingDest, { recursive: true });
for (const file of [
  "kinpage-horizontal-color.svg",
  "kinpage-horizontal-reversed.svg",
  "kinpage-horizontal-mono.svg",
]) {
  cpSync(join(root, "docs", "branding", file), join(brandingDest, file));
}
cpSync(join(root, "windows", "resources", "favicon.svg"), join(siteDist, "favicon.svg"));
cpSync(join(root, "windows", "resources", "favicon.ico"), join(siteDist, "favicon.ico"));

// Copy showcase screenshots (EN + ZH, Light + Dark) from docs/screenshots.
const screenshotFiles = [
  "workspace-dashboard.png",
  "workspace-dashboard-dark.png",
  "subscription-reader.png",
  "subscription-reader-dark.png",
  "writing-editor.png",
  "writing-editor-dark.png",
  "writing-metadata.png",
  "writing-metadata-dark.png",
  "writing-achievements.png",
  "writing-achievements-dark.png",
  "year-review.png",
  "year-review-dark.png",
  "settings.png",
  "settings-dark.png",
];

for (const localePrefix of ["", "en"]) {
  const srcDir = localePrefix
    ? join(root, "docs", "screenshots", localePrefix)
    : join(root, "docs", "screenshots");
  const destDir = localePrefix
    ? join(siteDist, "assets", "screenshots", localePrefix)
    : join(siteDist, "assets", "screenshots", "zh");
  mkdirSync(destDir, { recursive: true });
  for (const file of screenshotFiles) {
    const candidate = join(srcDir, file);
    if (existsSync(candidate)) {
      cpSync(candidate, join(destDir, file));
    }
  }
}

// Disable Jekyll processing on GitHub Pages.
writeFileSync(join(siteDist, ".nojekyll"), "", "utf8");

console.log(`Built Kinpage GitHub Pages site (v${version}) -> ${siteDist}`);
