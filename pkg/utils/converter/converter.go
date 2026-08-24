package converter

const MegaByte = 1 << 20

// BytesToMegabytes конвертирует размер из байтов в мегабайты.
func BytesToMegabytes(bytes int64) float64 {
	return float64(bytes) / float64(MegaByte)
}
