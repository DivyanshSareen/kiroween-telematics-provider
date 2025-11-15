package service

import "math"

// roundToDecimal rounds a float64 to the specified number of decimal places
func roundToDecimal(value float64, decimals int) float64 {
	multiplier := math.Pow(10, float64(decimals))
	return math.Round(value*multiplier) / multiplier
}
