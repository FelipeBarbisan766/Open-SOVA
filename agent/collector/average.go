package collector

type MovingAverage struct {
	samples []float64
	size    int
}

func NewMovingAverage(size int) *MovingAverage {
	size = max(size, 1)

	return &MovingAverage{samples: make([]float64, 0, size), size: size}
}

func (average *MovingAverage) Add(sample float64) float64 {
	if len(average.samples) == average.size {
		copy(average.samples, average.samples[1:])
		average.samples = average.samples[:average.size-1]
	}
	average.samples = append(average.samples, sample)

	var sum float64
	for _, value := range average.samples {
		sum += value
	}

	return sum / float64(len(average.samples))
}
