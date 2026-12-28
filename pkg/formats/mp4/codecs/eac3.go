package codecs

// EAC3 is the E-AC-3 (Enhanced AC-3 / Dolby Digital Plus) codec.
// Specification: ETSI TS 102 366 V1.4.1, Annex F.
type EAC3 struct {
	// <= 2.
	Fscod uint8

	// <= 8191.
	DataRate uint16

	Asvc bool

	// <= 7.
	Bsmod uint8

	// <= 7.
	Acmod uint8

	LfeOn bool

	// <= 8.
	NumDepSub uint8

	// <= 511.
	ChanLoc uint16

	// Deprecated: use Fscod to derive the sample rate.
	SampleRate int

	// Deprecated: use Acmod, LfeOn and ChanLoc to derive the channel count.
	ChannelCount int
}

// IsVideo implements Codec.
func (EAC3) IsVideo() bool {
	return false
}

func (*EAC3) isCodec() {}
