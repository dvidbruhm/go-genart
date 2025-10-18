package utils

import "image/color"

func Gray(gray uint8) color.Color {
	return color.RGBA{gray, gray, gray, uint8(255)}
}

func Rgb(red, green, blue uint8) color.Color {
	return color.RGBA{red, green, blue, uint8(255)}
}

func Rgba(red, green, blue, alpha uint8) color.Color {
	return color.RGBA{red, green, blue, alpha}
}
