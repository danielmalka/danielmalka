package svg

// Project holds the manual texts of one open source card.
type Project struct {
	Problem string `yaml:"problem"`
	Usage   string `yaml:"usage"`
}

// Content mirrors profile/content.yaml (manual texts).
type Content struct {
	Header struct {
		Title   string `yaml:"title"`
		Tagline string `yaml:"tagline"`
	} `yaml:"header"`
	DevHarness Project `yaml:"devharness"`
	Palco      Project `yaml:"palco"`
}
