package chclient

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDirModeFor(t *testing.T) {
	cases := map[os.FileMode]os.FileMode{
		0:    0755,
		0400: 0500,
		0600: 0700,
		0640: 0750,
		0644: 0755,
		0664: 0775,
		0700: 0700,
		0744: 0755,
		0755: 0755,
	}
	for fileMode, wantDirMode := range cases {
		assert.Equal(t, wantDirMode, dirModeFor(fileMode), "file mode %#o", fileMode)
	}
}
