package templates

type Template struct {
	ID       string    `yaml:"id"`
	Info     Info      `yaml:"info"`
	Requests []Request `yaml:"requests"`
	Matchers []Matcher `yaml:"matchers"`
}

type Info struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Severity    string `yaml:"severity"`
}

type Request struct {
	Method string   `yaml:"method"`
	Path   []string `yaml:"path"`
}

type Matcher struct {
	Type   string   `yaml:"type"`
	Words  []string `yaml:"words,omitempty"`
	Status []int    `yaml:"status,omitempty"`
	Regex  []string `yaml:"regex,omitempty"`
}
