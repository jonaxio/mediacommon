package eac3_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bluenviron/mediacommon/v2/pkg/codecs/eac3"
)

func TestSampleRate(t *testing.T) {
	for fscod, rate := range []int{48000, 44100, 32000} {
		sampleRate, err := eac3.SampleRate(uint8(fscod), 3)
		require.NoErrorf(t, err, "fscod=%d", fscod)
		require.Equalf(t, rate, sampleRate, "fscod=%d", fscod)
	}

	for fscod2, rate := range []int{24000, 22050, 16000} {
		sampleRate, err := eac3.SampleRate(3, uint8(fscod2))
		require.NoErrorf(t, err, "fscod2=%d", fscod2)
		require.Equalf(t, rate, sampleRate, "fscod2=%d", fscod2)
	}

	_, err := eac3.SampleRate(3, 3)
	require.EqualError(t, err, "invalid fscod")

	_, err = eac3.SampleRate(4, 0)
	require.EqualError(t, err, "invalid fscod")
}
