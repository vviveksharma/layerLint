// Shared rule catalog for /docs, /rules/:id pages, sitemap, and prerender.
// Keep IDs aligned with the CLI (`layerlint rules list`).

export const SITE_URL = 'https://layerlint.in'

export const rules = [
  {
    id: 'broad-copy-before-deps',
    ruleId: 'dockerfile/broad-copy-before-deps',
    title: 'Broad COPY Before Dependencies',
    severity: 'high',
    description:
      'Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.',
    why: 'Dependency layers rebuild whenever any source file changes, even if manifests did not.',
    badExample: `FROM node:18
COPY . .
RUN npm ci`,
    goodExample: `FROM node:18
COPY package.json package-lock.json ./
RUN npm ci
COPY . .`,
    cli: 'layerlint rules explain broad-copy-before-deps',
  },
  {
    id: 'manifest-without-lockfile',
    ruleId: 'dockerfile/manifest-without-lockfile',
    title: 'Manifest Without Lockfile',
    severity: 'high',
    description: 'Installing dependencies without copying the lockfile defeats reproducible builds.',
    why: 'Without a lockfile, installs can resolve different versions between builds.',
    badExample: `COPY package.json ./
RUN npm ci`,
    goodExample: `COPY package.json package-lock.json ./
RUN npm ci`,
    cli: 'layerlint rules explain manifest-without-lockfile',
  },
  {
    id: 'unpinned-base-image-tag',
    ruleId: 'dockerfile/unpinned-base-image-tag',
    title: 'Unpinned Base Image Tag',
    severity: 'medium',
    description: 'Using :latest or an implicit latest tag makes builds non-reproducible.',
    why: 'Base image contents can change under the same tag without notice.',
    badExample: `FROM node:latest`,
    goodExample: `FROM node:18.20.0`,
    cli: 'layerlint rules explain unpinned-base-image-tag',
  },
  {
    id: 'copying-secrets-into-image',
    ruleId: 'dockerfile/copying-secrets-into-image',
    title: 'Copying Secrets Into Image',
    severity: 'high',
    description: 'Secrets copied into layers remain in image history even if deleted later.',
    why: 'Anyone with the image can extract secrets from earlier layers.',
    badExample: `COPY .env /app/
COPY id_rsa /root/.ssh/`,
    goodExample: `RUN --mount=type=secret,id=npmrc,target=/root/.npmrc npm ci`,
    cli: 'layerlint rules explain copying-secrets-into-image',
  },
  {
    id: 'run-as-root',
    ruleId: 'dockerfile/run-as-root',
    title: 'Run As Root',
    severity: 'high',
    description: 'Containers default to root. Prefer a non-root USER before CMD/ENTRYPOINT.',
    why: 'A compromised process running as root has full container privileges.',
    badExample: `FROM node:18
CMD ["node", "server.js"]`,
    goodExample: `FROM node:18
RUN adduser -S appuser
USER appuser
CMD ["node", "server.js"]`,
    cli: 'layerlint rules explain run-as-root',
  },
  {
    id: 'missing-dockerignore',
    ruleId: 'dockerfile/missing-dockerignore',
    title: 'Missing .dockerignore',
    severity: 'medium',
    description:
      'Without .dockerignore, the build context may include .git, node_modules, secrets, and other unnecessary files.',
    why: 'Larger contexts slow builds and increase the chance of leaking sensitive files.',
    badExample: `# no .dockerignore next to the Dockerfile`,
    goodExample: `node_modules/
.git/
dist/
*.log
.env*`,
    cli: 'layerlint rules explain missing-dockerignore',
  },
  {
    id: 'build-without-cache-mount',
    ruleId: 'dockerfile/build-without-cache-mount',
    title: 'Build Without Cache Mount',
    severity: 'low',
    description: 'Package installs and compiles are faster when BuildKit cache mounts are used.',
    why: 'Without cache mounts, package managers re-download artifacts more often than needed.',
    badExample: `RUN npm ci`,
    goodExample: `RUN --mount=type=cache,target=/root/.npm npm ci`,
    cli: 'layerlint rules explain build-without-cache-mount',
  },
  {
    id: 'apt-update-without-install',
    ruleId: 'dockerfile/apt-update-without-install',
    title: 'apt-get update Separated From Install',
    severity: 'medium',
    description: 'Running apt-get update in a separate layer from install leaves a stale package index.',
    why: 'Cached update layers go stale and can install outdated packages.',
    badExample: `RUN apt-get update
RUN apt-get install -y curl`,
    goodExample: `RUN apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*`,
    cli: 'layerlint rules explain apt-update-without-install',
  },
  {
    id: 'multiple-broad-copies',
    ruleId: 'dockerfile/multiple-broad-copies',
    title: 'Multiple Broad Copies',
    severity: 'medium',
    description: 'Copying the full tree more than once wastes layers and hurts caching.',
    why: 'Repeated broad COPY instructions invalidate cache more often than necessary.',
    badExample: `COPY . .
RUN npm run build
COPY . .`,
    goodExample: `COPY package.json package-lock.json ./
RUN npm ci
COPY . .`,
    cli: 'layerlint rules explain multiple-broad-copies',
  },
  {
    id: 'redundant-dependency-install',
    ruleId: 'dockerfile/redundant-dependency-install',
    title: 'Redundant Dependency Install',
    severity: 'medium',
    description: 'Running the same dependency install more than once usually means layer ordering is wrong.',
    why: 'Duplicate installs add time without improving correctness.',
    badExample: `RUN npm install
RUN npm run build
RUN npm install`,
    goodExample: `COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build`,
    cli: 'layerlint rules explain redundant-dependency-install',
  },
  {
    id: 'add-instead-of-copy',
    ruleId: 'dockerfile/add-instead-of-copy',
    title: 'ADD Instead Of COPY',
    severity: 'low',
    description: 'ADD has magic behavior (auto-extract, remote URLs). Prefer COPY unless you need that behavior.',
    why: 'Unexpected ADD behavior makes Dockerfiles harder to reason about.',
    badExample: `ADD . /app/`,
    goodExample: `COPY . /app/`,
    cli: 'layerlint rules explain add-instead-of-copy',
  },
  {
    id: 'wget-curl-without-checksum',
    ruleId: 'dockerfile/wget-curl-without-checksum',
    title: 'Download Without Checksum',
    severity: 'high',
    description: 'Downloading binaries without verifying checksums is a supply-chain risk.',
    why: 'Tampered remote artifacts can be installed silently.',
    badExample: `RUN curl -L https://example.com/tool -o /usr/local/bin/tool`,
    goodExample: `RUN curl -L https://example.com/tool -o /usr/local/bin/tool && echo "<sha256>  /usr/local/bin/tool" | sha256sum -c -`,
    cli: 'layerlint rules explain wget-curl-without-checksum',
  },
  {
    id: 'missing-healthcheck',
    ruleId: 'dockerfile/missing-healthcheck',
    title: 'Missing HEALTHCHECK',
    severity: 'medium',
    description:
      'Services that EXPOSE a port should declare a HEALTHCHECK. CLI images without EXPOSE are skipped.',
    why: 'Orchestrators cannot distinguish a healthy service from a stuck process.',
    badExample: `FROM node:18
EXPOSE 8080
CMD ["node", "server.js"]`,
    goodExample: `FROM node:18
EXPOSE 8080
HEALTHCHECK CMD curl -f http://localhost:8080/health || exit 1
CMD ["node", "server.js"]`,
    cli: 'layerlint rules explain missing-healthcheck',
  },
]

export function getRule(id) {
  return rules.find((r) => r.id === id || r.ruleId === id || r.ruleId === `dockerfile/${id}`)
}

export function allRoutes() {
  return ['/', '/docs', '/download', ...rules.map((r) => `/rules/${r.id}`)]
}
