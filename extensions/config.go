package extensions

type ExtensionConfigurations struct {
	ImageMapMaker        ImageMapMakerConfig
	ProceduralGeneration ProceduralGenerationConfig
	WalkOnWater          WalkOnWaterConfig
	Animation            AnimationConfig
	ConnectedTextures    ConnectedTexturesConfig
	SmoothCamera         SmoothCameraConfig
	WheelZoom            WheelZoomConfig
}

type ImageMapMakerConfig struct {
	Enabled      bool
	MapMakerFile string
	SaveAs       string
}

type ProceduralGenerationConfig struct {
	Enabled bool
	Seed    int64
	Size    int
}

type WalkOnWaterConfig struct {
	Enabled bool
}

type AnimationConfig struct {
	Enabled bool
	Water   bool
}

type ConnectedTexturesConfig struct {
	Enabled bool
}

type SmoothCameraConfig struct {
	Enabled bool
}

type WheelZoomConfig struct {
	Enabled bool
}
