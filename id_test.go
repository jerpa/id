package id_test

import (
	"testing"

	"github.com/jerpa/id"
	"github.com/stretchr/testify/require"
)

func TestNew_WithVersion1(t *testing.T) {
	id.UseVersion1()
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.Len(t, d, 6)
	require.EqualValues(t, "faEMB9", d)
	id.UseVersion2()
}

func TestNew(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.Len(t, d, 6)
	require.EqualValues(t, "TGjPhi", d)
}

func TestShould_always_return_same_ID_for_same_input(t *testing.T) {
	type x struct {
		A int
		B string
	}
	a := x{
		A: 1,
		B: "2",
	}
	b := x{
		A: 1,
		B: "2",
	}
	d1 := id.New(a, "test", 6)
	d2 := id.New(b, "test", 6)

	require.EqualValues(t, d1, d2)
}

func TestNew6(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New6(s)

	require.Len(t, d, 6)
	require.EqualValues(t, id.New(s, "", 6), d)
}

func TestNew8(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New8(s)

	require.Len(t, d, 8)
	require.EqualValues(t, id.New(s, "", 8), d)
}

func TestNew12(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New12(s)

	require.Len(t, d, 12)
	require.EqualValues(t, id.New(s, "", 12), d)
}

func TestSliceToString(t *testing.T) {
	d := []id.ID{id.New8("test"), id.New8("test2")}

	require.EqualValues(t, []string{"qUqP5cyx", "EJ9LPFDX"}, id.SliceToString(d))
}

func TestPID(t *testing.T) {
	d := id.PID("test")

	require.EqualValues(t, "test", *d)
}

func TestID_Ptr(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.Equal(t, &d, d.Ptr())
}

func TestID_S(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.Equal(t, string(d), d.S())
}

func TestID_String(t *testing.T) {
	s := struct {
		A int
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.Equal(t, "TGjPhi", d.String())
}

func TestID_Included_Fields(t *testing.T) {
	s := struct {
		A int `id:"-"`
		B string
	}{
		A: 1,
		B: "2",
	}
	d := id.New(s, "test", 6)

	require.EqualValues(t, "EJ9LPF", d)
}

func TestID_IsEmpty(t *testing.T) {
	d := id.ID("")

	require.True(t, d.IsEmpty())
	d = id.New8("test")
	require.False(t, d.IsEmpty())
}
