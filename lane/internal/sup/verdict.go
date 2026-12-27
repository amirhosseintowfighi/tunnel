package sup

// What a carrier is worth. Answering a ping is not enough: a filter often lets
// the first packets of a flow through and cuts the rest.
const (
	Good = "good"
	Weak = "weak" // usable if there is nothing better
	Cut  = "cut"  // it answers, but hardly any traffic gets through
	Down = "down"
)

const (
	cutMbps  = 0.5 // less than this is of no use
	weakMbps = 2
	weakLoss = 20 // percent
)

// Rating judges a carrier by its last measurements.
func (c CState) Rating() string {
	switch {
	case !c.Up:
		return Down
	case c.SpeedAt.IsZero(): // not speed-tested yet
		if c.LossPct >= weakLoss {
			return Weak
		}
		return Good
	case c.DownMbps < cutMbps:
		return Cut
	case c.DownMbps < weakMbps || c.LossPct >= weakLoss:
		return Weak
	}
	return Good
}
