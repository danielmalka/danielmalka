package svg

// Content mirrors profile/content.yaml (manual texts).
type Content struct {
	Header struct {
		Title   string `yaml:"title"`
		Tagline string `yaml:"tagline"`
	} `yaml:"header"`
	About      string `yaml:"about"`
	DevHarness struct {
		Problem string `yaml:"problem"`
		Usage   string `yaml:"usage"`
	} `yaml:"devharness"`
	Agendador struct {
		Description string `yaml:"description"` // used only when GitHub has none
	} `yaml:"agendador"`
	Stack   []string `yaml:"stack"`
	Contact []struct {
		Title string `yaml:"title"`
		Hint  string `yaml:"hint"`
	} `yaml:"contact"`
	Leadership []string `yaml:"leadership"`
	Decide     []struct {
		Title string `yaml:"title"`
		Line  string `yaml:"line"`
	} `yaml:"decide"`
}
