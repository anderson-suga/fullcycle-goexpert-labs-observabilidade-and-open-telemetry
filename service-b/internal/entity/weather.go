package entity

// Weather represents weather information.
type Weather struct {
	 City string
	 TempC float64
}

// CalculateF converts Celsius to Fahrenheit.
func (w *Weather) CalculateF() float64 {
	return w.TempC*1.8 + 32
}

// CalculateK converts Celsius to Kelvin.
func (w *Weather) CalculateK() float64 {
	return w.TempC + 273
}