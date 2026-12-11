//go:build linux && !android

package clipboard

import (
	"fmt"

	"github.com/chinmay-sawant/ownframe/internal/diag"
)

func recoverX(x *xClient, where string) {
	if r := recover(); r != nil {
		diag.Error("ownframe clipboard: panic", "where", cleanLog(where), "panic", cleanLog(fmt.Sprint(r)))
		x.fail()
	}
}
