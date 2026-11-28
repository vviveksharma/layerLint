package rules

// Meta describes a rule for docs, `rules list`, and `rules explain`.
type Meta struct {
	ID          string `json:"id"`
	Severity    string `json:"severity"`
	Title       string `json:"title"`
	Description string `json:"description"`
	BadExample  string `json:"bad_example"`
	GoodExample string `json:"good_example"`
}

// AllMeta returns metadata for every built-in rule (docs + CLI share this).
func AllMeta() []Meta {
	return []Meta{
		{
			ID:          "dockerfile/broad-copy-before-deps",
			Severity:    "high",
			Title:       "Dependency install runs after broad source copy",
			Description: "Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.",
			BadExample:  "FROM node:18\nCOPY . .\nRUN npm ci",
			GoodExample: "FROM node:18\nCOPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .",
		},
		{
			ID:          "dockerfile/manifest-without-lockfile",
			Severity:    "high",
			Title:       "Dependency install without lockfile",
			Description: "Installing dependencies without copying the lockfile defeats reproducible builds.",
			BadExample:  "COPY package.json ./\nRUN npm ci",
			GoodExample: "COPY package.json package-lock.json ./\nRUN npm ci",
		},
		{
			ID:          "dockerfile/unpinned-base-image-tag",
			Severity:    "medium",
			Title:       "Unpinned base image tag",
			Description: "Using :latest or an implicit latest tag makes builds non-reproducible.",
			BadExample:  "FROM node:latest",
			GoodExample: "FROM node:18.20.0",
		},
		{
			ID:          "dockerfile/copying-secrets-into-image",
			Severity:    "high",
			Title:       "Secrets copied into the image",
			Description: "Secrets copied into layers remain in image history even if deleted later.",
			BadExample:  "COPY .env /app/\nCOPY id_rsa /root/.ssh/",
			GoodExample: "RUN --mount=type=secret,id=npmrc,target=/root/.npmrc npm ci",
		},
		{
			ID:          "dockerfile/run-as-root",
			Severity:    "high",
			Title:       "Container runs as root",
			Description: "Containers default to root. Prefer a non-root USER before CMD/ENTRYPOINT.",
			BadExample:  "FROM node:18\nCMD [\"node\", \"server.js\"]",
			GoodExample: "FROM node:18\nRUN adduser -S appuser\nUSER appuser\nCMD [\"node\", \"server.js\"]",
		},
		{
			ID:          "dockerfile/missing-dockerignore",
			Severity:    "medium",
			Title:       ".dockerignore file is missing",
			Description: "Without .dockerignore, the build context may include .git, node_modules, secrets, and other unnecessary files.",
			BadExample:  "# no .dockerignore next to the Dockerfile",
			GoodExample: "node_modules/\n.git/\ndist/\n*.log\n.env*",
		},
		{
			ID:          "dockerfile/build-without-cache-mount",
			Severity:    "low",
			Title:       "Build without BuildKit cache mount",
			Description: "Package installs and compiles are faster when BuildKit cache mounts are used.",
			BadExample:  "RUN npm ci",
			GoodExample: "RUN --mount=type=cache,target=/root/.npm npm ci",
		},
		{
			ID:          "dockerfile/apt-update-without-install",
			Severity:    "medium",
			Title:       "apt-get update separated from install",
			Description: "Running apt-get update in a separate layer from install leaves a stale package index.",
			BadExample:  "RUN apt-get update\nRUN apt-get install -y curl",
			GoodExample: "RUN apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*",
		},
		{
			ID:          "dockerfile/multiple-broad-copies",
			Severity:    "medium",
			Title:       "Multiple broad COPY instructions",
			Description: "Copying the full tree more than once wastes layers and hurts caching.",
			BadExample:  "COPY . .\nRUN npm run build\nCOPY . .",
			GoodExample: "COPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .",
		},
		{
			ID:          "dockerfile/redundant-dependency-install",
			Severity:    "medium",
			Title:       "Redundant dependency install",
			Description: "Running the same dependency install more than once usually means layer ordering is wrong.",
			BadExample:  "RUN npm install\nRUN npm run build\nRUN npm install",
			GoodExample: "COPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .\nRUN npm run build",
		},
		{
			ID:          "dockerfile/add-instead-of-copy",
			Severity:    "low",
			Title:       "ADD used instead of COPY",
			Description: "ADD has magic behavior (auto-extract, remote URLs). Prefer COPY unless you need that behavior.",
			BadExample:  "ADD . /app/",
			GoodExample: "COPY . /app/",
		},
		{
			ID:          "dockerfile/wget-curl-without-checksum",
			Severity:    "high",
			Title:       "Download without checksum verification",
			Description: "Downloading binaries without verifying checksums is a supply-chain risk.",
			BadExample:  "RUN curl -L https://example.com/tool -o /usr/local/bin/tool",
			GoodExample: "RUN curl -L https://example.com/tool -o /usr/local/bin/tool && echo \"<sha256>  /usr/local/bin/tool\" | sha256sum -c -",
		},
		{
			ID:          "dockerfile/missing-healthcheck",
			Severity:    "medium",
			Title:       "Missing HEALTHCHECK instruction",
			Description: "Services that EXPOSE a port should declare a HEALTHCHECK so orchestrators can detect unhealthy processes. CLI images without EXPOSE are skipped.",
			BadExample:  "FROM node:18\nEXPOSE 8080\nCMD [\"node\", \"server.js\"]",
			GoodExample: "FROM node:18\nEXPOSE 8080\nHEALTHCHECK CMD curl -f http://localhost:8080/health || exit 1\nCMD [\"node\", \"server.js\"]",
		},
	}
}

// LookupMeta returns metadata for a rule ID (with or without the dockerfile/ prefix).
func LookupMeta(id string) (Meta, bool) {
	normalized := id
	for _, m := range AllMeta() {
		if m.ID == normalized || m.ID == "dockerfile/"+normalized || trimRulePrefix(m.ID) == trimRulePrefix(normalized) {
			return m, true
		}
	}
	return Meta{}, false
}

func trimRulePrefix(id string) string {
	const prefix = "dockerfile/"
	if len(id) > len(prefix) && id[:len(prefix)] == prefix {
		return id[len(prefix):]
	}
	return id
}
