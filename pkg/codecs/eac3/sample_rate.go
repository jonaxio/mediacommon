package eac3

import "github.com/bluenviron/mediacommon/v2/pkg/codecs/ac3"

// SampleRate returns the sample rate.
func SampleRate(fscod, fscod2 uint8) (int, error) {
	if fscod == 3 {
		n, err := ac3.SampleRate(fscod2)
		return n / 2, err
	}

	return ac3.SampleRate(fscod)
}
