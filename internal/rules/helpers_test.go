package rules

import "testing"

func TestIsCopyOrAdd(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    bool
	}{
		{"COPY command", "COPY", true},
		{"ADD command", "ADD", true},
		{"RUN command", "RUN", false},
		{"FROM command", "FROM", false},
		{"empty string", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isCopyOrAdd(tt.command); got != tt.want {
				t.Errorf("isCopyOrAdd(%q) = %v, want %v", tt.command, got, tt.want)
			}
		})
	}
}

func TestIsBroadCopy(t *testing.T) {
	tests := []struct {
		name string
		args string
		want bool
	}{
		{"COPY dot dot", "COPY . .", true},
		{"COPY dot slash", "COPY . /", true},
		{"ADD dot dot", "ADD . .", true},
		{"ADD dot slash", "ADD . /", true},
		{"specific file COPY", "COPY package.json ./", false},
		{"COPY to specific dir", "COPY src/ /app/src/", false},
		{"empty args", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isBroadCopy(tt.args); got != tt.want {
				t.Errorf("isBroadCopy(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestIsDependencyInstall(t *testing.T) {
	tests := []struct {
		name string
		args string
		want bool
	}{
		{"npm install", "RUN npm install", true},
		{"npm ci", "RUN npm ci", true},
		{"go mod download", "RUN go mod download", true},
		{"pip install", "RUN pip install -r requirements.txt", true},
		{"yarn install", "RUN yarn install", true},
		{"pnpm install", "RUN pnpm install", true},
		{"poetry install", "RUN poetry install", true},
		{"bundle install", "RUN bundle install", true},
		{"composer install", "RUN composer install", true},
		{"go build not dep install", "RUN go build -o app", false},
		{"echo command", "RUN echo hello", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDependencyInstall(tt.args); got != tt.want {
				t.Errorf("isDependencyInstall(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestIsInterStageCopy(t *testing.T) {
	tests := []struct {
		name string
		args string
		want bool
	}{
		{"inter-stage copy", "COPY --from=builder /app/bin /usr/local/bin/", true},
		{"normal copy", "COPY package.json ./", false},
		{"chown copy", "COPY --chown=node package.json ./", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isInterStageCopy(tt.args); got != tt.want {
				t.Errorf("isInterStageCopy(%q) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}

func TestExtractSourceFiles(t *testing.T) {
	tests := []struct {
		name string
		args string
		want []string
	}{
		{"single file", "COPY package.json ./", []string{"package.json"}},
		{"multiple files", "COPY package.json package-lock.json ./", []string{"package.json", "package-lock.json"}},
		{"with chown flag", "COPY --chown=node package.json ./", []string{"package.json"}},
		{"broad copy", "COPY . .", []string{"."}},
		{"too few fields", "COPY ./", nil},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractSourceFiles(tt.args)
			if len(got) != len(tt.want) {
				t.Errorf("extractSourceFiles(%q) = %v, want %v", tt.args, got, tt.want)
				return
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("extractSourceFiles(%q)[%d] = %q, want %q", tt.args, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestIsScratchImage(t *testing.T) {
	tests := []struct {
		name  string
		image string
		want  bool
	}{
		{"scratch", "scratch", true},
		{"golang", "golang", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isScratchImage(tt.image); got != tt.want {
				t.Errorf("isScratchImage(%q) = %v, want %v", tt.image, got, tt.want)
			}
		})
	}
}

func TestIsDigestPinned(t *testing.T) {
	tests := []struct {
		name  string
		image string
		want  bool
	}{
		{"digest pinned", "node@sha256:abc123", true},
		{"tag pinned", "node:18", false},
		{"no tag", "node", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDigestPinned(tt.image); got != tt.want {
				t.Errorf("isDigestPinned(%q) = %v, want %v", tt.image, got, tt.want)
			}
		})
	}
}

func TestIsVariableImage(t *testing.T) {
	tests := []struct {
		name  string
		image string
		want  bool
	}{
		{"dollar variable", "$BASE_IMAGE", true},
		{"braced variable", "${BASE_IMAGE}:${VERSION}", true},
		{"normal image", "node:18", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isVariableImage(tt.image); got != tt.want {
				t.Errorf("isVariableImage(%q) = %v, want %v", tt.image, got, tt.want)
			}
		})
	}
}
