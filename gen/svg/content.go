package svg

// Content mirrors profile/content.yaml (manual texts).
type Content struct {
	Header struct {
		Title   string `yaml:"title"`
		Tagline string `yaml:"tagline"`
	} `yaml:"header"`
	DevHarness struct {
		Problem string `yaml:"problem"`
		Usage   string `yaml:"usage"`
	} `yaml:"devharness"`
	Agendador struct {
		Description string `yaml:"description"` // used only when GitHub has none
	} `yaml:"agendador"`
}
