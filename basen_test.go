package basen

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"math/big"
	"testing"
)

var tests = []struct {
	encoding  *Encoding
	decoded   string
	encoded   string
	decodeErr error
}{
	{
		encoding: Base62Encoding,
		decoded:  " ",
		encoded:  "W",
	},
	{
		encoding: Base58Encoding,
		decoded:  " ",
		encoded:  "Z",
	},
	{
		encoding: Base62Encoding,
		decoded:  "hello world",
		encoded:  "AAwf93rvy4aWQVw",
	},
	{
		encoding: Base58Encoding,
		decoded:  "hello world",
		encoded:  "StV1DL6CwTryKyV",
	},
	{
		encoding:  Base62Encoding,
		encoded:   "-",
		decodeErr: errInvalidCharacter{base: 62, char: '-'},
	},
	{
		encoding:  Base58Encoding,
		encoded:   "-",
		decodeErr: errInvalidCharacter{base: 58, char: '-'},
	},
}

func TestEncode(t *testing.T) {
	for _, test := range tests {
		if test.decodeErr != nil {
			continue
		}

		t.Run(test.decoded, func(t *testing.T) {
			actual := test.encoding.EncodeToString([]byte(test.decoded))
			if actual != test.encoded {
				t.Fatalf("got %q; want %q", actual, test.encoded)
			}
		})
	}
}

func TestDecode(t *testing.T) {
	for _, test := range tests {
		t.Run(test.decoded, func(t *testing.T) {
			actual, err := test.encoding.DecodeString(test.encoded)
			if err != test.decodeErr {
				t.Fatalf("got error %#v; want %#v", err, test.decodeErr)
			}
			if string(actual) != test.decoded {
				t.Fatalf("got %q; want %q", actual, test.decoded)
			}
		})
	}
}

func TestLeadingZeroBytes(t *testing.T) {
	for _, tt := range []struct {
		encoding *Encoding
		decoded  []byte
		encoded  string
	}{
		{Base58Encoding, []byte{}, ""},
		{Base58Encoding, []byte{0}, "1"},
		{Base58Encoding, []byte{0, 0}, "11"},
		{Base58Encoding, []byte{0, 1}, "12"},
		{Base58Encoding, []byte{0, 2}, "13"},
		{Base58Encoding, []byte{0, 0, 58}, "1121"},
		{Base62Encoding, []byte{0, 0, 62}, "0010"},
		{NewEncoding("ab"), []byte{0, 0, 2}, "aaba"},
	} {
		if got := tt.encoding.EncodeToString(tt.decoded); got != tt.encoded {
			t.Errorf("EncodeToString(%x) = %q, want %q", tt.decoded, got, tt.encoded)
		}
		got, err := tt.encoding.DecodeString(tt.encoded)
		if err != nil || !bytes.Equal(got, tt.decoded) {
			t.Errorf("DecodeString(%q) = %x, %v, want %x", tt.encoded, got, err, tt.decoded)
		}
		if max := tt.encoding.DecodedLen(len(tt.encoded)); max < len(tt.decoded) {
			t.Errorf("DecodedLen(%d) = %d, need at least %d", len(tt.encoded), max, len(tt.decoded))
		}
	}
}

func TestBase62EncodeDecode(t *testing.T) {
	bytez := []byte{0x01, 0xaa, 0xff}
	for _, b := range bytez {
		expected := []byte{b}
		t.Run(fmt.Sprintf("%#x", b), func(t *testing.T) {
			for i := 0; i < 5; i++ {
				expected = append(expected, expected...)
				t.Run(fmt.Sprintf("%d", 2<<uint(1)), func(t *testing.T) {
					s := Base62Encoding.EncodeToString(expected)
					actual, err := Base62Encoding.DecodeString(s)
					if err != nil {
						t.Fatalf("error decoding %q: %s", s, err)
					}
					if !bytes.Equal(actual, expected) {
						t.Fatalf("%q got %x; want %x", s, actual, expected)
					}
				})
			}
		})
	}
}

func TestBase58EncodeDecode(t *testing.T) {
	bytez := []byte{0x01, 0xaa, 0xff}
	for _, b := range bytez {
		expected := []byte{b}
		t.Run(fmt.Sprintf("%#x", b), func(t *testing.T) {
			for i := 0; i < 5; i++ {
				expected = append(expected, expected...)
				t.Run(fmt.Sprintf("%d", 2<<uint(1)), func(t *testing.T) {
					s := Base58Encoding.EncodeToString(expected)
					actual, err := Base58Encoding.DecodeString(s)
					if err != nil {
						t.Fatalf("error decoding %q: %s", s, err)
					}
					if !bytes.Equal(actual, expected) {
						t.Fatalf("got %x; want %x", actual, expected)
					}
				})
			}
		})
	}
}

func TestErrInvalidCharacter_String(t *testing.T) {
	err := errInvalidCharacter{base: 13, char: 'z'}
	expected := "string contains invalid base13 character: 'z'"

	if actual := err.Error(); actual != expected {
		t.Fatalf("expected error %q; got %q", expected, actual)
	}
}

func TestEncodeDecodeInt64(t *testing.T) {
	tests := []struct {
		encoding  *Encoding
		decoded   int64
		encoded   string
		decodeErr error
	}{
		{
			encoding: Base62Encoding,
			decoded:  32,
			encoded:  "W",
		},
		{
			encoding: Base58Encoding,
			decoded:  32,
			encoded:  "Z",
		},
		{
			encoding:  Base62Encoding,
			encoded:   "-",
			decodeErr: errInvalidCharacter{base: 62, char: '-'},
		},
		{
			encoding:  Base58Encoding,
			encoded:   "-",
			decodeErr: errInvalidCharacter{base: 58, char: '-'},
		},
	}

	for _, test := range tests {
		t.Run(test.encoded, func(t *testing.T) {
			if test.decodeErr == nil {
				t.Run("encode", func(t *testing.T) {
					actual := test.encoding.EncodeInt64ToString(test.decoded)
					if actual != test.encoded {
						t.Fatalf("got %q; want %q", actual, test.encoded)
					}
				})

			}

			t.Run("decode", func(t *testing.T) {
				actual, err := test.encoding.DecodeStringToInt64(test.encoded)
				if err != test.decodeErr {
					t.Fatalf("got error %#v; want %#v", err, test.decodeErr)
				}
				if actual != test.decoded {
					t.Fatalf("got %d; want %d", actual, test.decoded)
				}
			})
		})
	}
}

func TestBase62EncodeDecodeInt64(t *testing.T) {
	for i := uint(0); i < 6; i++ {
		expected := int64(2<<i - 1)
		t.Run(fmt.Sprintf("%d", expected), func(t *testing.T) {
			s := Base62Encoding.EncodeInt64ToString(expected)
			actual, err := Base62Encoding.DecodeStringToInt64(s)
			if err != nil {
				t.Fatalf("error decoding %q: %s", s, err)
			}
			if actual != expected {
				t.Fatalf("%q got %x; want %x", s, actual, expected)
			}
		})
	}
}

func TestBase58EncodeDecodeInt64(t *testing.T) {
	for i := uint(0); i < 6; i++ {
		expected := int64(2<<i - 1)
		t.Run(fmt.Sprintf("%d", expected), func(t *testing.T) {
			s := Base58Encoding.EncodeInt64ToString(expected)
			actual, err := Base58Encoding.DecodeStringToInt64(s)
			if err != nil {
				t.Fatalf("error decoding %q: %s", s, err)
			}
			if actual != expected {
				t.Fatalf("%q got %x; want %x", s, actual, expected)
			}
		})
	}
}

var benchmarkEncodeResult string

func BenchmarkBase62EncodeToString(b *testing.B) {
	buf := []byte{0xff}
	for i := 0; i < 4; i++ {
		buf = append(buf, buf...)
		b.Run(fmt.Sprintf("%d bytes", 2<<uint(i)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchmarkEncodeResult = Base62Encoding.EncodeToString(buf)
			}
		})
	}
}

var benchmarkDecodeResult []byte

func BenchmarkBase62DecodeString(b *testing.B) {
	buf := []byte{0xff}
	for i := 0; i < 4; i++ {
		buf = append(buf, buf...)
		enc := Base62Encoding.EncodeToString(buf)
		b.Run(fmt.Sprintf("%d bytes", 2<<uint(i)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchmarkDecodeResult, _ = Base62Encoding.DecodeString(enc)
			}
		})
	}
}

func BenchmarkBase64EncodeToString(b *testing.B) {
	buf := []byte{0xff}
	for i := 0; i < 4; i++ {
		buf = append(buf, buf...)
		b.Run(fmt.Sprintf("%d bytes", 2<<uint(i)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchmarkEncodeResult = base64.StdEncoding.EncodeToString(buf)
			}
		})
	}
}

func BenchmarkBase62EncodeBigIntToString(b *testing.B) {
	buf := []byte{0xff}
	for i := 0; i < 4; i++ {
		buf = append(buf, buf...)
		n := new(big.Int).SetBytes(buf)
		b.Run(fmt.Sprintf("%d bytes", 2<<uint(i)), func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				benchmarkEncodeResult = Base62Encoding.EncodeBigIntToString(n)
			}
		})
	}
}
