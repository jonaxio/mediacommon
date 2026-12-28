package ac3

import "fmt"

// SampleRate returns the sample rate.
// Specification: ETSI TS 102 366, section 4.4.1.3 (Table 4.1).
func SampleRate(fscod uint8) (int, error) {
	switch fscod {
	case 0:
		return 48000, nil
	case 1:
		return 44100, nil
	case 2:
		return 32000, nil
	default:
		return 0, fmt.Errorf("invalid fscod")
	}
}
