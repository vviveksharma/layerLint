package scanner

import (
	"github.com/vviveksharma/layerLint/internal/models"
	"github.com/vviveksharma/layerLint/internal/rules"
)

func DefaultRules() []models.Rule {
	return []models.Rule{
		rules.BroadCopyBeforeDepsRule{},
		rules.MissingDockerIgnore{},
		rules.ManifestWithoutLockfile{},
		rules.BuildWithoutCacheMount{},
		rules.MultipleBroadCopies{},
		rules.UnpinnedBaseImageTag{},
		rules.CopyingSecretsintoImage{},
		rules.AptUpdateWithoutInstall{},
		rules.RedundantDependencyInstall{},
		rules.RunAsRoot{},
		rules.WgetCurlWithoutChecksum{},
		rules.AddInsteadOfCopy{},
		rules.MissingHealthcheck{},
	}
}

func ScanDockerfile(file string, instructions []models.Instruction) []models.Finding {
	return scan(file, instructions, true)
}

// ScanDockerfileContent lints in-memory Dockerfile content. Filesystem-dependent
// rules (for example, the adjacent .dockerignore check) are skipped because
// there is no real file on disk, and findings are attributed to "Dockerfile".
func ScanDockerfileContent(instructions []models.Instruction) []models.Finding {
	return scan("Dockerfile", instructions, false)
}

func scan(file string, instructions []models.Instruction, withFilesystem bool) []models.Finding {
	var findings []models.Finding

	for _, rule := range DefaultRules() {
		if !withFilesystem && rules.RequiresFilesystemContext(rule.ID()) {
			continue
		}
		findings = append(findings, rule.Check(file, instructions)...)
	}

	return findings
}
