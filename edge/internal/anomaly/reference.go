package anomaly

import "math"

// ReferenceConfig configures the kept reference of ADR-0012 (component C):
// a level learned over the first Windows windows and never adapted, against
// which a slowly smoothed level is compared as a ratio. Windows == 0 turns it
// off.
type ReferenceConfig struct {
	// Windows is how many windows the reference is learned over.
	Windows int
	// Alpha is the per-window factor of the smoothed level (0 < Alpha <= 1).
	Alpha float64
	// EnterRatio: the channel is in drift when smoothed / reference reaches it.
	EnterRatio float64
	// ExitRatio: drift ends when the ratio falls below it (< EnterRatio).
	ExitRatio float64
}

// reference tracks one channel against its kept reference. The zero value
// with a zero config is off and costs nothing.
type reference struct {
	cfg    ReferenceConfig
	n      int
	sum    float64
	level  float64 // the kept reference
	smooth float64
	ready  bool
	active bool
}

// update takes the channel's value for one window and returns whether the
// channel is in drift.
func (r *reference) update(x float64) bool {
	if r.cfg.Windows <= 0 {
		return false
	}
	if !r.ready {
		r.sum += x
		r.n++
		if r.n >= r.cfg.Windows {
			r.level = r.sum / float64(r.n)
			r.smooth = r.level
			r.ready = true
		}
		return false
	}
	r.smooth = (1-r.cfg.Alpha)*r.smooth + r.cfg.Alpha*x
	ratio := r.ratio()
	if r.active {
		r.active = ratio >= r.cfg.ExitRatio
	} else {
		r.active = ratio >= r.cfg.EnterRatio
	}
	return r.active
}

// ratio is smoothed / reference, 0 before the reference is learned or when
// it is zero (a silent channel has nothing to drift from).
func (r *reference) ratio() float64 {
	if !r.ready || r.level <= 0 {
		return 0
	}
	return r.smooth / r.level
}

// spread estimates a channel's spread from window-to-window differences
// (ADR-0012, component A): half the squared difference of consecutive values
// has the variance of the noise as its mean, and a slow ramp barely moves it.
type spread struct {
	prev  float64
	have  bool
	v     float64 // exponential average of d²/2
	warmN int
	warmV float64
}

// warm adds a warm-up value; finish turns the warm-up into the first estimate.
func (s *spread) warm(x float64) {
	if s.have {
		d := x - s.prev
		s.warmV += d * d / 2
		s.warmN++
	}
	s.prev, s.have = x, true
}

func (s *spread) finish() {
	if s.warmN > 0 {
		s.v = s.warmV / float64(s.warmN)
	}
}

// observe records x as the latest value without changing the estimate (used
// while the channel is in anomaly, when the estimate is frozen).
func (s *spread) observe(x float64) { s.prev, s.have = x, true }

// update folds x into the estimate with factor alpha.
func (s *spread) update(x, alpha float64) {
	if s.have {
		d := x - s.prev
		s.v = (1-alpha)*s.v + alpha*d*d/2
	}
	s.prev, s.have = x, true
}

func (s *spread) std() float64 { return math.Sqrt(s.v) }
