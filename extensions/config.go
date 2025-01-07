package extensions

type ExtensionConfigurations struct {
	ImageMapMaker ImageMapMakerConfig
}

type ImageMapMakerConfig struct {
	Enabled      bool
	MapMakerFile string
	SaveAs       string
}
