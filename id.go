package id

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"reflect"
	"regexp"
)

type ID string

var cleaner = regexp.MustCompile(`[^a-zA-Z0-9]+`)
var version = 2

func UseVersion1() {
	version = 1
}

func UseVersion2() {
	version = 2
}

// New creates a new ID based on the given object
func New(o any, salt string, length int) ID {
	v := reflect.ValueOf(o)
	h := sha1.New()
	if version == 2 && v.Kind() == reflect.Struct {
		for i := range v.NumField() {
			field := v.Type().Field(i)
			if idTag := field.Tag.Get("id"); idTag == "-" {
				continue
			}
			if v.Field(i).CanInterface() {
				h.Write([]byte(fmt.Sprintf("%v", v.Field(i).Interface())))
			}
		}
		h.Write([]byte(salt))
	} else {
		h.Write([]byte(fmt.Sprintf("%v%s", o, salt)))
	}
	res := base64.URLEncoding.EncodeToString(h.Sum(nil))
	res = cleaner.ReplaceAllString(res, "")

	if length > len(res) {
		length = len(res)
	}
	return ID(res[0:length])
}

// New6 creates an ID with the length of 6
func New6(o any) ID {
	return New(o, "", 6)
}

// New8 creates an ID with the length of 8
func New8(o any) ID {
	return New(o, "", 8)
}

// New12 creates an ID with the length of 12
func New12(o any) ID {
	return New(o, "", 12)
}

// SliceToString converts a slice of IDs to a slice of strings
func SliceToString(val []ID) []string {
	res := []string{}
	for _, v := range val {
		res = append(res, string(v))
	}
	return res
}

// PointerSliceToString converts a slice of pointers to IDs to a slice of strings
func PointerSliceToString(val []*ID) []string {
	res := []string{}
	for _, v := range val {
		if v != nil {
			res = append(res, string(*v))
		}
	}
	return res
}

// PID creates a new ID based on the given string and returns a pointer to it
func PID(v string) *ID {
	v = cleaner.ReplaceAllString(v, "")
	d := ID(v)
	return &d
}

// Ptr returns the pointer to the ID
func (d ID) Ptr() *ID {
	return &d
}

// S returns the string representation of the ID
func (d ID) S() string {
	return d.String()
}

// String returns the string representation of the ID
func (d ID) String() string {
	return string(d)
}

// IsEmpty checks if the ID is empty
func (d ID) IsEmpty() bool {
	return d == ""
}

// FromString creates a new ID based on the given string. The given string will be the ID (with all non-alphanumeric characters removed)
func FromString(s string) ID {
	s = cleaner.ReplaceAllString(s, "")

	return ID(s)
}
