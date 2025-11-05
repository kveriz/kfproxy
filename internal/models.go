package internal

type App struct {
	App struct {
		Common    Common     `yaml:"common"`
		Instances []Instance `yaml:"instances"`
	}
}

type Common struct {
	Config Config `yaml:"config"`
}

type Instance struct {
	Name   string `yaml:"name"`
	Config Config `yaml:"config"`
}

type Config map[string]string
