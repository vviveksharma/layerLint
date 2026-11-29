package models

type Instruction struct {
	Command string
	Args    string
	Line    int
}

type Finding struct {
	RuleID     string `json:"rule_id"`
	Severity   string `json:"severity"`
	File       string `json:"file"`
	Line       int    `json:"line"`
	Title      string `json:"title"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

type Rule interface {
	ID() string
	Check(file string, instructions []Instruction) []Finding
}
