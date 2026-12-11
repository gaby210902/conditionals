package exercises

// TemperatureLabel erwartet eine Temperatur in Grad Celsius und
// liefert einen String, der die Temperatur als Wort beschreibt.
//
// TODO
func TemperatureLabel(celsius int) string {
	if celsius < 0 { // wenn die Temp weniger als 0 ist
		return "freezing"
	}
	if celsius < 20 { // wenn die Temp weniger als 20 ist
		return "cold"
	}
	return "warm" // wenn Temp die andere Temp hat
}
