package imageclient

// ImageClient defines the interface for image generation.
type ImageClient interface {
	// GenerateImage generates an image from a text prompt and returns the URL.
	GenerateImage(prompt string) (string, error)
}
