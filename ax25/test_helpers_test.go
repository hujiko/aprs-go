package ax25

import (
	"testing"

	"github.com/hujiko/aprs-go/tnc2"
)

var ParseStrict = tnc2.ParseStrict

func assertExactError(t *testing.T, got error, want string) {
	t.Helper()
	if got == nil || got.Error() != want {
		t.Fatalf("error = %v, want %q", got, want)
	}
}

type nilCommonPacket struct{}

func (nilCommonPacket) PacketType() string      { return "" }
func (nilCommonPacket) HeaderMetadata() *Header { return nil }
func (nilCommonPacket) Recipients() []string    { return nil }
