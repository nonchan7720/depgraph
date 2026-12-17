package treesitter

import "testing"

// A Go function's signature is its parameter and result types without names; a struct's is its
// field names, sorted. OwnType marks a function whose signature names a type of its own package.
func TestGoSignatures(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "go.mod", "module example.com/app\n")
	writeFile(t, root, "a/a.go", `package a

import (
	"context"
	"time"
)

type Option func(*Store)

type Store struct {
	now  func() time.Time
	a, b int
	*Embedded
	context.Context
}

type Empty struct{}

func WithClock(now func() time.Time) Option { return nil }
func ParseFlag(s string) (bool, bool)      { return false, false }
func Sum(xs ...int) (total int)            { return 0 }
func Pair(a, b string) error               { return nil }
func Wait(ctx context.Context, d time.Duration) {}
func Load(path string) (*Store, error)     { return nil, nil }
func Keys[K comparable, V any](m map[K]V) []K { return nil }
func Each(f func(Store) bool)              {}
func Untyped()                             {}
`)
	fg := resolve(t, root, "a/a.go")
	for _, c := range []struct {
		name, signature string
		own             bool
	}{
		{"Store", "Context,Embedded,a,b,now", false},
		{"Empty", "", false},
		{"WithClock", "(func() time.Time)(Option)", true},
		{"ParseFlag", "(string)(bool,bool)", false},
		{"Sum", "(...int)(int)", false},
		{"Pair", "(string,string)(error)", false},
		{"Wait", "(context.Context,time.Duration)()", false},
		{"Load", "(string)(*Store,error)", true},
		// a type parameter is not a type of the package
		{"Keys", "(map[K]V)([]K)", false},
		{"Each", "(func(Store) bool)()", true},
		{"Untyped", "()()", false},
	} {
		s := symbol(t, fg, c.name)
		if s.Signature != c.signature || s.OwnType != c.own {
			t.Errorf("%s: signature %q own %v; want %q %v", c.name, s.Signature, s.OwnType, c.signature, c.own)
		}
	}
}
