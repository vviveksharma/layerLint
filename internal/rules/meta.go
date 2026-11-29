package rules

// Severity levels used across rule metadata and findings. Rule implementations
// must use these constants so metadata and emitted findings cannot drift.
const (
	SeverityHigh   = "high"
	SeverityMedium = "medium"
	SeverityLow    = "low"
)

// SeverityAliases are accepted when comparing user-provided thresholds.
var SeverityAliases = map[string]int{
	SeverityLow:    1,
	SeverityMedium: 2,
	SeverityHigh:   3,
}

// Meta describes a rule for docs, `rules list`, generated website data, and
// `rules explain`. It is the single source of truth for rule metadata.
type Meta struct {
	ID                     string   `json:"id"`
	Slug                   string   `json:"slug"`
	DefaultSeverity        string   `json:"default_severity"`
	SeveritiesEmitted      []string `json:"severities_emitted"`
	Title                  string   `json:"title"`
	Description            string   `json:"description"`
	Why                    string   `json:"why"`
	Impact                 string   `json:"impact"`
	Fix                    string   `json:"fix"`
	Category               string   `json:"category"`
	BadExample             string   `json:"bad_example"`
	GoodExample            string   `json:"good_example"`
	NeedsFilesystemContext bool     `json:"needs_filesystem_context"`
}

// AllMeta returns metadata for every built-in rule (docs + CLI share this).
func AllMeta() []Meta {
	return []Meta{
		{
			ID:                "dockerfile/broad-copy-before-deps",
			Slug:              "broad-copy-before-deps",
			DefaultSeverity:   SeverityHigh,
			SeveritiesEmitted: []string{SeverityHigh},
			Title:             "Dependency install runs after broad source copy",
			Description:       "Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.",
			Why:               "Dependency layers rebuild whenever any source file changes, even if dependency manifests did not.",
			Impact:            "Every code change re-runs dependency installation, so CI feedback takes longer.",
			Fix:               "Copy only dependency manifests first, install dependencies, then copy the rest of the source.",
			Category:          "Layer Caching",
			BadExample:        "FROM node:18\nCOPY . .\nRUN npm ci",
			GoodExample:       "FROM node:18\nCOPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .",
		},
		{
			ID:                "dockerfile/manifest-without-lockfile",
			Slug:              "manifest-without-lockfile",
			DefaultSeverity:   SeverityHigh,
			SeveritiesEmitted: []string{SeverityHigh, SeverityMedium},
			Title:             "Dependency install without lockfile",
			Description:       "Installing dependencies without copying the lockfile defeats reproducible builds.",
			Why:               "Without a lockfile, installs can resolve different versions between builds.",
			Impact:            "Non-reproducible builds and version drift between environments.",
			Fix:               "Copy the lockfile alongside the manifest and install with npm ci or --frozen-lockfile.",
			Category:          "Reproducibility",
			BadExample:        "COPY package.json ./\nRUN npm ci",
			GoodExample:       "COPY package.json package-lock.json ./\nRUN npm ci",
		},
		{
			ID:                "dockerfile/unpinned-base-image-tag",
			Slug:              "unpinned-base-image-tag",
			DefaultSeverity:   SeverityMedium,
			SeveritiesEmitted: []string{SeverityMedium},
			Title:             "Unpinned base image tag",
			Description:       "Using :latest or an implicit latest tag makes builds non-reproducible.",
			Why:               "The image behind a moving tag can change without notice.",
			Impact:            "Builds that worked yesterday can change or break today.",
			Fix:               "Pin a specific version tag or a digest.",
			Category:          "Security & Stability",
			BadExample:        "FROM node:latest",
			GoodExample:       "FROM node:18.20.0",
		},
		{
			ID:                "dockerfile/copying-secrets-into-image",
			Slug:              "copying-secrets-into-image",
			DefaultSeverity:   SeverityHigh,
			SeveritiesEmitted: []string{SeverityHigh},
			Title:             "Secrets copied into the image",
			Description:       "Secrets copied into layers remain in image history even if deleted later.",
			Why:               "Copied files stay in earlier image layers even if a later instruction deletes them.",
			Impact:            "Anyone with the image can extract credentials from layer history.",
			Fix:               "Use BuildKit secrets (--mount=type=secret) or runtime environment variables.",
			Category:          "Security",
			BadExample:        "COPY .env /app/\nCOPY id_rsa /root/.ssh/",
			GoodExample:       "RUN --mount=type=secret,id=npmrc,target=/root/.npmrc npm ci",
		},
		{
			ID:                "dockerfile/run-as-root",
			Slug:              "run-as-root",
			DefaultSeverity:   SeverityHigh,
			SeveritiesEmitted: []string{SeverityHigh},
			Title:             "Container runs as root",
			Description:       "Containers default to root. Prefer a non-root USER before CMD/ENTRYPOINT.",
			Why:               "A compromised process running as root has full container privileges.",
			Impact:            "Container compromise becomes a host-level risk and can violate admission policies.",
			Fix:               "Create a non-root user and set USER before CMD/ENTRYPOINT.",
			Category:          "Security",
			BadExample:        "FROM node:18\nCMD [\"node\", \"server.js\"]",
			GoodExample:       "FROM node:18\nRUN adduser -S appuser\nUSER appuser\nCMD [\"node\", \"server.js\"]",
		},
		{
			ID:                     "dockerfile/missing-dockerignore",
			Slug:                   "missing-dockerignore",
			DefaultSeverity:        SeverityMedium,
			SeveritiesEmitted:      []string{SeverityMedium},
			Title:                  ".dockerignore file is missing",
			Description:            "Without .dockerignore, the build context may include .git, node_modules, secrets, and other unnecessary files.",
			Why:                    "Larger contexts slow builds and can leak sensitive files.",
			Impact:                 "Slower builds and a higher chance of copying secrets or build artifacts.",
			Fix:                    "Add a .dockerignore that excludes .git, node_modules, build output, and secrets.",
			Category:               "Build Optimization",
			BadExample:             "# no .dockerignore next to the Dockerfile",
			GoodExample:            "node_modules/\n.git/\ndist/\n*.log\n.env*",
			NeedsFilesystemContext: true,
		},
		{
			ID:                "dockerfile/build-without-cache-mount",
			Slug:              "build-without-cache-mount",
			DefaultSeverity:   SeverityLow,
			SeveritiesEmitted: []string{SeverityLow},
			Title:             "Build without BuildKit cache mount",
			Description:       "Package installs and compiles are faster when BuildKit cache mounts are used.",
			Why:               "Without cache mounts, package managers re-download artifacts more often than needed.",
			Impact:            "Repeated downloads add time and network use on each build.",
			Fix:               "Add --mount=type=cache for the package-manager cache directory.",
			Category:          "Build Optimization",
			BadExample:        "RUN npm ci",
			GoodExample:       "RUN --mount=type=cache,target=/root/.npm npm ci",
		},
		{
			ID:                "dockerfile/apt-update-without-install",
			Slug:              "apt-update-without-install",
			DefaultSeverity:   SeverityMedium,
			SeveritiesEmitted: []string{SeverityMedium, SeverityLow},
			Title:             "apt-get update separated from install",
			Description:       "Running apt-get update in a separate layer from install leaves a stale package index.",
			Why:               "A cached update layer goes stale, and unneeded recommended packages inflate the image.",
			Impact:            "Stale package lists and larger images with a wider attack surface.",
			Fix:               "Combine update and install in one RUN, add --no-install-recommends, and clean /var/lib/apt/lists.",
			Category:          "Layer Caching",
			BadExample:        "RUN apt-get update\nRUN apt-get install -y curl",
			GoodExample:       "RUN apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*",
		},
		{
			ID:                "dockerfile/multiple-broad-copies",
			Slug:              "multiple-broad-copies",
			DefaultSeverity:   SeverityMedium,
			SeveritiesEmitted: []string{SeverityMedium},
			Title:             "Multiple broad COPY instructions",
			Description:       "Copying the full tree more than once wastes layers and hurts caching.",
			Why:               "Repeated broad COPY instructions invalidate cache more often than necessary.",
			Impact:            "Extra layers and unnecessary rebuilds.",
			Fix:               "Use one broad copy at the end, after dependency installation.",
			Category:          "Layer Caching",
			BadExample:        "COPY . .\nRUN npm run build\nCOPY . .",
			GoodExample:       "COPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .",
		},
		{
			ID:                "dockerfile/redundant-dependency-install",
			Slug:              "redundant-dependency-install",
			DefaultSeverity:   SeverityMedium,
			SeveritiesEmitted: []string{SeverityMedium},
			Title:             "Redundant dependency install",
			Description:       "Running the same dependency install more than once usually means layer ordering is wrong.",
			Why:               "Duplicate installs add time without improving correctness.",
			Impact:            "Longer builds and larger intermediate images.",
			Fix:               "Install dependencies once per stage and fix the layer ordering.",
			Category:          "Build Optimization",
			BadExample:        "RUN npm install\nRUN npm run build\nRUN npm install",
			GoodExample:       "COPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .\nRUN npm run build",
		},
		{
			ID:                "dockerfile/add-instead-of-copy",
			Slug:              "add-instead-of-copy",
			DefaultSeverity:   SeverityLow,
			SeveritiesEmitted: []string{SeverityLow},
			Title:             "ADD used instead of COPY",
			Description:       "ADD has magic behavior (auto-extract, remote URLs). Prefer COPY unless you need that behavior.",
			Why:               "Unexpected ADD behavior makes Dockerfiles harder to reason about.",
			Impact:            "Surprising auto-extraction or remote fetches during builds.",
			Fix:               "Use COPY unless you specifically need ADD's archive extraction or URL support.",
			Category:          "Best Practices",
			BadExample:        "ADD . /app/",
			GoodExample:       "COPY . /app/",
		},
		{
			ID:                "dockerfile/wget-curl-without-checksum",
			Slug:              "wget-curl-without-checksum",
			DefaultSeverity:   SeverityHigh,
			SeveritiesEmitted: []string{SeverityHigh},
			Title:             "Download without checksum verification",
			Description:       "Downloading binaries without verifying checksums is a supply-chain risk.",
			Why:               "Tampered remote artifacts can be installed silently.",
			Impact:            "Supply-chain compromise of the resulting image.",
			Fix:               "Verify downloads with a checksum obtained from the official source.",
			Category:          "Security",
			BadExample:        "RUN curl -L https://example.com/tool -o /usr/local/bin/tool",
			GoodExample:       "RUN curl -L https://example.com/tool -o /usr/local/bin/tool && echo \"<sha256>  /usr/local/bin/tool\" | sha256sum -c -",
		},
		{
			ID:                "dockerfile/missing-healthcheck",
			Slug:              "missing-healthcheck",
			DefaultSeverity:   SeverityMedium,
			SeveritiesEmitted: []string{SeverityMedium},
			Title:             "Missing HEALTHCHECK instruction",
			Description:       "Services that EXPOSE a port should declare a HEALTHCHECK so orchestrators can detect unhealthy processes. CLI images without EXPOSE are skipped.",
			Why:               "Orchestrators cannot distinguish a healthy service from a stuck process.",
			Impact:            "Risky rollouts and no automatic recovery from stuck processes.",
			Fix:               "Add a HEALTHCHECK that probes a real health endpoint.",
			Category:          "Production Readiness",
			BadExample:        "FROM node:18\nEXPOSE 8080\nCMD [\"node\", \"server.js\"]",
			GoodExample:       "FROM node:18\nEXPOSE 8080\nHEALTHCHECK CMD curl -f http://localhost:8080/health || exit 1\nCMD [\"node\", \"server.js\"]",
		},
	}
}

// LookupMeta returns metadata for a rule ID (with or without the dockerfile/ prefix).
func LookupMeta(id string) (Meta, bool) {
	normalized := trimRulePrefix(id)
	for _, m := range AllMeta() {
		if trimRulePrefix(m.ID) == normalized {
			return m, true
		}
	}
	return Meta{}, false
}

// MetaForRuleID returns metadata for an exact rule ID.
func MetaForRuleID(id string) (Meta, bool) {
	for _, m := range AllMeta() {
		if m.ID == id {
			return m, true
		}
	}
	return Meta{}, false
}

// RequiresFilesystemContext reports whether a rule inspects files on disk
// (for example, looking for an adjacent .dockerignore).
func RequiresFilesystemContext(id string) bool {
	m, ok := LookupMeta(id)
	return ok && m.NeedsFilesystemContext
}

func trimRulePrefix(id string) string {
	const prefix = "dockerfile/"
	if len(id) > len(prefix) && id[:len(prefix)] == prefix {
		return id[len(prefix):]
	}
	return id
}
