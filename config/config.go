package config

type ConfigStruct struct {
	CurrentPage int
}

var Config = &ConfigStruct{
	CurrentPage: 1,
}
