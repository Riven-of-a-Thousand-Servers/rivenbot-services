package config

type Backfill struct {
	DeadLetter DeadLetter `json:"deadLetter"`
	TuiEnabled bool       `json:"tui"`
	Walker     FileWalker `json:"walker"`
	Processor  Processor  `json:"processor"`
}

type FileWalker struct {
	RootDir     string `json:"rootDir"`
	Filepattern string `json:"pattern"`
	MaxLines    int    `json:"lines"` // 0 = no limit
	MaxFiles    int    `json:"files"` // 0 = no limit
}

type Processor struct {
	Workers int    `json:"workers"`
	ApiKey  string `json:"apiKey"`
}

type DeadLetter struct {
	Filename string `json:"name"`
}
