package tzpolygon

type tzPolygon struct {
	pts []float64
}

func (t *tzPolygon) Contains(testY, testX float64) (inside bool) {
	inside = false
	n := len(t.pts)
	yj := t.pts[n-2]
	xj := t.pts[n-1]
	for i := 0; i < n; {
		yi := t.pts[i]
		i += 1
		xi := t.pts[i]
		i += 1

		if ((yi > testY) != (yj > testY)) && (testX < (xj-xi)*(testY-yi)/(yj-yi)+xi-0.0001) {
			inside = !inside
		}
		xj = xi
		yj = yi
	}
	return
}

func CreatetzPolygon(f ...float64) tzPolygon {
	return tzPolygon{pts: f}
}

var Poly []tzPolygon

func init() {

	Poly = make([]tzPolygon, 3053)

	initializer1()
	initializer2()
	initializer1()
	initializer3()
	initializer4()
	initializer5()
	initializer6()
	initializer7()
	initializer8()
	initializer9()
	initializer10()
	initializer11()
	initializer12()
	initializer13()
	initializer14()
	initializer15()
	initializer16()
	initializer17()
	initializer18()
	initializer19()
	initializer20()
	initializer21()
	initializer22()
	initializer23()
	initializer24()
	initializer25()
	initializer26()
	initializer27()
	initializer28()
	initializer29()
	initializer30()
	initializer31()
}
