package config

type Backfill struct {
	DeadLetter DeadLetter `json:"deadLetter"`
	TuiEnabled bool       `json:"tui"`
	Walker     FileWalker `json:"walker"`
	Processor  Processor  `json:"processor"`
}

type FileWalker struct {
	RootDir     string `json:"root_dir,omitempty"`
	Filepattern string `json:"pattern,omitempty"`
	Lines       int    `json:"lines,omitempty"`
	Files       int    `json:"files,omitempty"`
}

type Processor struct {
	Workers int    `json:"workers"`
	ApiKey  string `json:"apiKey"`
}

type DeadLetter struct {
	Filename string `json:"name"`
}
