package properties_test

import (
	"bytes"
	"errors"
	"io"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/aileron-projects/go-properties"
	"github.com/aileron-projects/go-tester"
)

func TestNewProperties(t *testing.T) {
	t.Parallel()
	t.Run("nil map", func(t *testing.T) {
		p := properties.NewProperties(nil)
		v, err := p.Get("test")
		tester.AssertEqual(t, nil, v)
		tester.AssertEqualErr(t, properties.ErrNotFound, err)
	})
	t.Run("non-nil map", func(t *testing.T) {
		p := properties.NewProperties(map[string]string{"test": "value"})
		v, err := p.Get("test")
		tester.AssertEqual(t, any("value"), v)
		tester.AssertEqualErr(t, nil, err)
	})
}

func TestProperties(t *testing.T) {
	t.Parallel()
	t.Run("supported data types", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("string", "test")
		p.Set("bool", "true")
		p.Set("int", "-123")
		p.Set("int8", "-123")
		p.Set("int16", "-123")
		p.Set("int32", "-123")
		p.Set("int64", "-123")
		p.Set("uint", "123")
		p.Set("uint8", "123")
		p.Set("uint16", "123")
		p.Set("uint32", "123")
		p.Set("uint64", "123")
		p.Set("float32", "123.45")
		p.Set("float64", "123.45")
		p.Set("complex64", "123+456i")
		p.Set("complex128", "123+456i")
		tester.AssertEqual(t, "test", mustGet[string](p, "string"))
		tester.AssertEqual(t, true, mustGet[bool](p, "bool"))
		tester.AssertEqual(t, -123, mustGet[int](p, "int"))
		tester.AssertEqual(t, -123, mustGet[int8](p, "int8"))
		tester.AssertEqual(t, -123, mustGet[int16](p, "int16"))
		tester.AssertEqual(t, -123, mustGet[int32](p, "int32"))
		tester.AssertEqual(t, -123, mustGet[int64](p, "int64"))
		tester.AssertEqual(t, 123, mustGet[uint](p, "uint"))
		tester.AssertEqual(t, 123, mustGet[uint8](p, "uint8"))
		tester.AssertEqual(t, 123, mustGet[uint16](p, "uint16"))
		tester.AssertEqual(t, 123, mustGet[uint32](p, "uint32"))
		tester.AssertEqual(t, 123, mustGet[uint64](p, "uint64"))
		tester.AssertEqual(t, 123.45, mustGet[float32](p, "float32"))
		tester.AssertEqual(t, 123.45, mustGet[float64](p, "float64"))
		tester.AssertEqual(t, 123+456i, mustGet[complex64](p, "complex64"))
		tester.AssertEqual(t, 123+456i, mustGet[complex128](p, "complex128"))
	})
	t.Run("unsupported string type", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("writer", "test")
		w, err := p.GetAs[io.Writer]("writer")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, nil, w)
	})
	t.Run("named types", func(t *testing.T) {
		type myString string
		type myBool bool
		type myInt int
		type myUint8 uint8
		type myFloat64 float64
		type myComplex128 complex128
		p := properties.NewProperties(nil)
		p.Set("string", "test")
		p.Set("bool", "true")
		p.Set("int", "-123")
		p.Set("uint8", "123")
		p.Set("float64", "123.45")
		p.Set("complex128", "123+456i")
		p.Set("duration", "10")
		tester.AssertEqual(t, myString("test"), mustGet[myString](p, "string"))
		tester.AssertEqual(t, myBool(true), mustGet[myBool](p, "bool"))
		tester.AssertEqual(t, myInt(-123), mustGet[myInt](p, "int"))
		tester.AssertEqual(t, myUint8(123), mustGet[myUint8](p, "uint8"))
		tester.AssertEqual(t, myFloat64(123.45), mustGet[myFloat64](p, "float64"))
		tester.AssertEqual(t, myComplex128(123+456i), mustGet[myComplex128](p, "complex128"))
		// time.Duration is parsed as int64 (nanoseconds).
		tester.AssertEqual(t, 10*time.Nanosecond, mustGet[time.Duration](p, "duration"))
	})
	t.Run("named type parse error", func(t *testing.T) {
		type myInt8 int8
		p := properties.NewProperties(nil)
		p.Set("duration", "10s")
		p.Set("int8", "128")
		d, err := p.GetAs[time.Duration]("duration")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, 0, d)
		i, err := p.GetAs[myInt8]("int8")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, 0, i)
	})
	t.Run("named unsupported type", func(t *testing.T) {
		type myWriter io.Writer
		p := properties.NewProperties(nil)
		p.Set("writer", "test")
		w, err := p.GetAs[myWriter]("writer")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, true, errors.Is(err, properties.ErrConvert))
		tester.AssertEqual(t, nil, w)
	})
	t.Run("type conversion success", func(t *testing.T) {
		p := properties.NewProperties(nil)
		var buf bytes.Buffer
		p.Set("buffer", &buf)
		w, err := p.GetAs[io.Writer]("buffer")
		tester.AssertEqualErr(t, nil, err)
		w.Write([]byte("test"))
		tester.AssertEqual(t, "test", buf.String())
	})
	t.Run("type conversion failed", func(t *testing.T) {
		p := properties.NewProperties(nil)
		var buf bytes.Buffer
		p.Set("buffer", &buf)
		c, err := p.GetAs[io.Closer]("buffer")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, nil, c)
	})
	t.Run("key not found", func(t *testing.T) {
		p := properties.NewProperties(nil)
		c, err := p.GetAs[string]("not-exist")
		tester.AssertEqualErr(t, properties.ErrNotFound, err)
		tester.AssertEqual(t, "", c)
	})
	t.Run("nested keys from shallow", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("foo", "FOO")
		p.Set("foo.bar", "BAR")
		p.Set("foo.bar.baz", "BAZ")
		tester.AssertEqual(t, "FOO", mustGet[string](p, "foo"))
		tester.AssertEqual(t, "BAR", mustGet[string](p, "foo.bar"))
		tester.AssertEqual(t, "BAZ", mustGet[string](p, "foo.bar.baz"))
	})
	t.Run("nested keys from deep", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("foo.bar.baz", "BAZ")
		p.Set("foo.bar", "BAR")
		p.Set("foo", "FOO")
		tester.AssertEqual(t, "FOO", mustGet[string](p, "foo"))
		tester.AssertEqual(t, "BAR", mustGet[string](p, "foo.bar"))
		tester.AssertEqual(t, "BAZ", mustGet[string](p, "foo.bar.baz"))
	})
	t.Run("nested key not found", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("foo", "FOO")
		p.Set("foo.bar.baz", "BAZ")
		c, err := p.GetAs[string]("foo.bar")
		tester.AssertEqualErr(t, properties.ErrNotFound, err)
		tester.AssertEqual(t, "", c)
	})
	t.Run("missing key with existing siblings", func(t *testing.T) {
		p := properties.NewProperties(map[string]string{"a.b": "1"})
		for _, key := range []string{"missing", "a.c", "a.b.c", "missing.x"} {
			v, err := p.Get(key)
			tester.AssertEqualErr(t, properties.ErrNotFound, err)
			tester.AssertEqual(t, nil, v)
			n, err := p.GetAs[int](key)
			tester.AssertEqualErr(t, properties.ErrNotFound, err)
			tester.AssertEqual(t, 0, n)
		}
	})
	t.Run("int and uint use platform size", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("int.max", strconv.Itoa(math.MaxInt))
		p.Set("int.min", strconv.Itoa(math.MinInt))
		p.Set("uint.max", strconv.FormatUint(math.MaxUint, 10))
		tester.AssertEqual(t, math.MaxInt, mustGet[int](p, "int.max"))
		tester.AssertEqual(t, math.MinInt, mustGet[int](p, "int.min"))
		tester.AssertEqual(t, uint(math.MaxUint), mustGet[uint](p, "uint.max"))
		if strconv.IntSize == 64 {
			p.Set("uint.over32", "4294967296")
			tester.AssertEqual(t, uint64(4294967296), uint64(mustGet[uint](p, "uint.over32")))
		}
	})
	t.Run("int and uint out of range", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("int", "9223372036854775808")
		p.Set("uint", "18446744073709551616")
		i, err := p.GetAs[int]("int")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, 0, i)
		u, err := p.GetAs[uint]("uint")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, 0, u)
	})
	t.Run("complex128 keeps float64 precision", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("complex128", "1.0000000001+0.0000000001i")
		tester.AssertEqual(t, 1.0000000001+0.0000000001i, mustGet[complex128](p, "complex128"))
	})
	t.Run("complex64 out of range", func(t *testing.T) {
		p := properties.NewProperties(nil)
		p.Set("complex64", "1e300+0i")
		c, err := p.GetAs[complex64]("complex64")
		tester.AssertEqualErr(t, &properties.Error{Type: "convert"}, err)
		tester.AssertEqual(t, 0, c)
	})
}

func mustGet[T any](p *properties.Properties, key string) T {
	v, err := p.GetAs[T](key)
	if err != nil {
		panic(err)
	}
	return v
}
