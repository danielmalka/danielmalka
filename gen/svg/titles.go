package svg

// Section is one README section; its title is a banner image.
type Section struct{ Slug, Num, Name string }

// Sections lists the README sections in order.
var Sections = []Section{
	{"sobre", "01", "Sobre"},
	{"decido", "02", "Como decido"},
	{"lideranca", "03", "Liderança"},
	{"opensource", "04", "Open source"},
	{"projeto", "05", "Projeto próprio"},
	{"escrevendo", "06", "Escrevendo"},
	{"stack", "07", "Stack"},
	{"atividade", "08", "Atividade"},
	{"contato", "09", "Fale comigo"},
}

// File is the output name under profile/.
func (s Section) File() string { return "title-" + s.Slug + ".svg" }

// Title renders the 1200x80 section banner.
func Title(s Section) ([]byte, error) {
	return render("title", struct {
		Base
		Num, Name string
	}{newBase(width, 80, s.Num+" / "+s.Name), s.Num, s.Name})
}

// Button is one top-of-README link button.
type Button struct {
	Slug, Label string
	Primary     bool
}

// Buttons lists the buttons in order; URLs live in the README.
var Buttons = []Button{
	{"linkedin", "LinkedIn", false},
	{"site", "danlemos.com.br", false},
	{"email", "contato@danlemos.com.br", false},
	{"curriculo", "Baixar currículo", true},
}

// File is the output name under profile/.
func (b Button) File() string { return "btn-" + b.Slug + ".svg" }

// Render draws the button at its natural size (the width follows the label).
func (b Button) Render() ([]byte, error) {
	w := chipWidth(b.Label, 22, 60) + 12
	return render("button", struct {
		Base
		Label   string
		Primary bool
	}{newBase(w, 56, b.Label), b.Label, b.Primary})
}
