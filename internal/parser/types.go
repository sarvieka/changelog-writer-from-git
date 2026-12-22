package parser

// Footer is a commit-message footer preserved by the parser.
type Footer struct {
	Token string
	Value string
}

// ParsedCommit contains the Conventional Commit fields and selected footer data.
type ParsedCommit struct {
	Hash             string
	Type             string
	Scope            string
	Description      string
	Conventional     bool
	Breaking         bool
	BreakingDetails  string
	RevertReferences []string
	MigrationFooters []Footer
}


/*
ParsedCommit object: 
Example ParsedCommit{
    Hash:        "a81f23",
    Type:        "feat",
    Scope:       "auth",
    Description: "add Google login",
    Breaking:    false,
}

*/