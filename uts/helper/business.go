package helper

func ComputeMaxSKS(ipk *float64) int {
	if ipk == nil {
		return 18
	}
	switch {
	case *ipk >= 3.00:
		return 24
	case *ipk >= 2.50:
		return 21
	default:
		return 18
	}
}
