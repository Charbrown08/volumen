package cubo

func eleva3(lado float64) float64 {
	return lado * lado * lado
}

func Volumen(lado float64) float64 {
	return eleva3(lado)
}