package server

import "image"

// imgOrNil avoids storing a typed nil *image.RGBA in an image.Image interface.
func imgOrNil(p *image.RGBA) image.Image {
	if p == nil {
		return nil
	}
	return p
}
