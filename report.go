package main

type scanReport struct {
	Format      string       `json:"format"`
	Version     int          `json:"version"`
	ScannedAt   string       `json:"scanned_at"`
	Machine     scanMachine  `json:"machine"`
	Files       []scanFile   `json:"files"`
	Suggestions []suggestion `json:"suggestions"`
	Issues      []scanIssue  `json:"issues"`
}

type scanMachine struct {
	OS       string `json:"os,omitempty"`
	Hostname string `json:"hostname"`
	Platform string `json:"platform"`
}

type scanFile struct {
	ID       string `json:"id"`
	Path     string `json:"path"`
	Contents string `json:"contents"`
	Owner    string `json:"owner,omitempty"`
	Mode     string `json:"mode,omitempty"`
	Package  string `json:"package"`
}

type suggestion struct {
	Title string   `json:"title"`
	Type  string   `json:"type"`
	Files []string `json:"files"`
}

type scanIssue struct {
	Path   string   `json:"path"`
	Reason string   `json:"reason"`
	Files  []string `json:"files,omitempty"`
}
