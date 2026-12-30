package ac3_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bluenviron/mediacommon/v2/pkg/codecs/ac3"
)

func TestSampleRate(t *testing.T) {
	for fscod, rate := range []int{48000, 44100, 32000} {
		sampleRate, err := ac3.SampleRate(uint8(fscod))
		require.NoErrorf(t, err, "fscod=%d", fscod)
		require.Equalf(t, rate, sampleRate, "fscod=%d", fscod)
	}

	_, err := ac3.SampleRate(3)
	require.EqualError(t, err, "invalid fscod")
}
