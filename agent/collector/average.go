package collector

// MovingAverage keeps the most recent samples and calculates their mean.
type MovingAverage struct {
	samples []float64
	size    int
}

// NewMovingAverage creates an average over a window of the given size (at least 1).
func NewMovingAverage(size int) *MovingAverage {
	size = max(size, 1)

	return &MovingAverage{samples: make([]float64, 0, size), size: size}
}

// Add stores a sample, drops the oldest one if the window is full
// and returns the current average.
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
