package rules

import "strings"

// isCopyOrAdd returns true if the command is COPY or ADD.
func isCopyOrAdd(command string) bool {
	return command == "COPY" || command == "ADD"
}

// isBroadCopy checks if the instruction args represent a broad copy (COPY . . or ADD . /).
// Note: Args contains the full original line including the command keyword.
func isBroadCopy(args string) bool {
	broadPatterns := []string{
		"COPY . .",
		"COPY . /",
		"ADD . .",
		"ADD . /",
	}
	for _, p := range broadPatterns {
		if strings.Contains(args, p) {
			return true
		}
	}
	return false
}

// isDependencyInstall checks if args contain a known dependency install command.
func isDependencyInstall(args string) bool {
	patterns := []string{
		"go mod download",
		"npm install",
		"npm ci",
		"pnpm install",
		"yarn install",
		"pip install",
		"poetry install",
		"bundle install",
		"composer install",
	}
	for _, pattern := range patterns {
		if strings.Contains(args, pattern) {
			return true
		}
	}
	return false
}

// isInterStageCopy checks if a COPY/ADD instruction uses --from= flag (inter-stage copy).
func isInterStageCopy(args string) bool {
	return strings.Contains(args, "--from=")
}

// extractSourceFiles extracts the source file names from a COPY/ADD instruction's args.
// It skips the command keyword, any --flags, and the last token (destination).
// Example: "COPY --chown=node package.json package-lock.json ./" → ["package.json", "package-lock.json"]
func extractSourceFiles(args string) []string {
	fields := strings.Fields(args)
	if len(fields) < 3 {
		return nil
	}

	middle := fields[1 : len(fields)-1]

	var sources []string
	for _, f := range middle {
		if strings.HasPrefix(f, "--") {
			continue
		}
		sources = append(sources, f)
	}
	return sources
}

// isScratchImage returns true if the image name is the special Docker scratch image.
func isScratchImage(imageName string) bool {
	return imageName == "scratch"
}

// isDigestPinned returns true if the image reference uses a digest (@sha256:...).
func isDigestPinned(imageName string) bool {
	return strings.Contains(imageName, "@")
}

// isVariableImage returns true if the image name contains build arg variables.
func isVariableImage(imageName string) bool {
	return strings.Contains(imageName, "$")
}
