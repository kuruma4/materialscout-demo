package core

// OfferScore uses price 40%, spec fit 25%, delivery 15%, supplier 10%, quality docs 10%.
func OfferScore(price, spec, delivery, supplier, quality float64) int {
	weighted := clamp(price)*.40 + clamp(spec)*.25 + clamp(delivery)*.15 + clamp(supplier)*.10 + clamp(quality)*.10
	return int(weighted + .5)
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
