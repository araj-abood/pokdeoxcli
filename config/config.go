package config

type ConfigStruct struct {
	NextPage     string
	PreviousPage string
}

var Config = &ConfigStruct{
	NextPage:     "",
	PreviousPage: "",
}
