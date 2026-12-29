package trit

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// ErrUnknownValue is returned when we try to convert Unknown to bool.
var ErrUnknownValue = errors.New("cannot convert Unknown to bool")

// ErrInvalidTrit is returned when a textual value cannot be parsed as a Trit.
var ErrInvalidTrit = errors.New("invalid trit value")

// Trit represents a trinary digit, which can take on three distinct
// states: False, Unknown, or True. This type is a fundamental unit of
// trinary or ternary logic systems, including trinary computers and
// balanced ternary systems.
type Trit int8

const (
	// False represents the Trit state equivalent to 'false' in binary
	// logic. It is represented by a negative value (-1) in the underlying
	// int8 type.
	//
	// *Any negative numbers are also considered False.
	False Trit = -1

	// Unknown represents an unknown or indeterminate Trit state. It is
	// beneficial in scenarios where a "maybe" state is required.
	// Unknown is represented by a zero value in the underlying int8 type.
	Unknown Trit = 0

	// True represents the Trit state equivalent to 'true' in binary
	// logic. It is represented by a positive value (1) in the underlying
	// int8 type.
	//
	// *Any positive numbers are also considered True.
	True Trit = 1
)

// Default is a method that checks if the value of the Trit is Unknown.
// If it is, it sets the Trit to the given Trit argument.
//
// Example usage:
//
//	t := trit.Unknown
//	t.Default(trit.True)
//	fmt.Println(t.String()) // Output: True
func (t *Trit) Default(trit Trit) Trit {
	if t.Val() == Unknown {
		*t = trit.Val()
	}

	return *t
}

// TrueIfUnknown is a method that checks if the value of the Trit is Unknown.
// If it is, it sets the Trit to True.
// It then returns the updated Trit.
//
// Example usage:
//
//	t := trit.Unknown
//	t.TrueIfUnknown()
//	fmt.Println(t.String()) // Output: True
func (t *Trit) TrueIfUnknown() Trit {
	if t.Val() == Unknown {
		*t = True
	}

	return *t
}

// FalseIfUnknown is a method that checks if the value of the Trit is Unknown.
// If it is, it sets the Trit to False.
// It then returns the updated Trit.
//
// Example usage:
//
//	t := trit.Unknown
//	t.FalseIfUnknown()
//	fmt.Println(t.String()) // Output: False
func (t *Trit) FalseIfUnknown() Trit {
	if t.Val() == Unknown {
		*t = False
	}

	return *t
}

// Clean resets the Trit to Unknown regardless of its current state and
// returns the updated Trit. It is the counterpart of Set/Default: use it to
// discard a previously determined value and fall back to the indeterminate
// zero state.
//
// Example usage:
//
//	t := trit.True
//	t.Clean()
//	fmt.Println(t.String()) // Output: Unknown
func (t *Trit) Clean() Trit {
	*t = Unknown
	return *t
}

// IsFalse returns true if the Trit value represents a False state, which
// is any negative number in the underlying int8 type.
//
// Example usage:
//
//	t := trit.Trit(-2)
//	fmt.Println(t.IsFalse()) // Output: true
func (t Trit) IsFalse() bool {
	return int8(t) < 0
}

// IsUnknown returns true if the Trit value represents a Unknown state, which
// is zero in the underlying int8 type.
//
// Example usage:
//
//	t := trit.Trit(0)
//	fmt.Println(t.IsUnknown()) // Output: true
func (t Trit) IsUnknown() bool {
	return int8(t) == 0
}

// IsTrue returns true if the Trit value represents a True state, which
// is any positive number in the underlying int8 type.
//
// Example usage:
//
//	t := trit.Trit(2)
//	fmt.Println(t.IsTrue()) // Output: true
func (t Trit) IsTrue() bool {
	return int8(t) > 0
}

// Set assigns a Trit value based on the given integer. Negative values
// are interpreted as False, zero as Unknown, and positive values as True.
//
// Example usage:
//
//	var t trit.Trit
//	t.Set(-2)
//	fmt.Println(t.String()) // Output: False
func (t *Trit) Set(v int) Trit {
	switch {
	case v < 0:
		*t = False
	case v > 0:
		*t = True
	default:
		*t = Unknown
	}

	return *t
}

// Val returns the normalized Trit value if a Trit was not properly
// initialized using the predefined constants (False, Unknown, True).
// If a Trit was set using an int8 value other than -1, 0, or 1, Val
// maps it to the closest Trit value.
//
// Example usage:
//
//	t := trit.Trit(7)
//	fmt.Println(t.Val().String()) // Output: True
func (t Trit) Val() Trit {
	if t.IsFalse() {
		return False
	}

	if t.IsTrue() {
		return True
	}

	return Unknown
}

// Norm normalizes the Trit value. If a Trit was set using an int8
// value other than -1, 0, or 1, Norm maps it to the closest Trit value.
//
// Example usage:
//
//	t := trit.Trit(7)
//	t.Norm()
//	fmt.Println(t.Int()) // Output: 1
func (t *Trit) Norm() Trit {
	*t = t.Val()
	return *t
}

// Int returns the underlying int8 value of a Trit in the form of an int.
// It first normalizes the Trit value and then returns it as an int.
//
// Example usage:
//
//	t := trit.Trit(7)
//	fmt.Println(t.Int()) // Output: 1
func (t Trit) Int() int {
	return int(t.Val())
}

// String returns a string representation of a Trit value.
// The possible return values are "False", "Unknown", and "True".
//
// Example usage:
//
//	t := trit.True
//	fmt.Println(t.String()) // Output: True
func (t Trit) String() string {
	switch t.Val() {
	case False:
		return "False"
	case True:
		return "True"
	}

	return "Unknown"
}

// Operation lookup tables.
//
// Every Trit normalizes to one of {-1, 0, 1}; adding 1 maps it to a 0..2 index
// in the order (False, Unknown, True). A base logic operation is therefore a
// single table lookup. Keeping the truth tables as data, rather than as chains
// of conditionals, makes them a direct, auditable transcription of the tables
// documented above: the code is the specification. The derived operations
// (Nand, Nor, Nxor, Nimp, Neq, Min, Max) remain compositions of these bases so
// they can never drift out of sync.
var (
	// notTable indexes by a.Val()+1: F->T, U->U, T->F.
	notTable = [3]Trit{True, Unknown, False}

	// The binary tables index by [a.Val()+1][b.Val()+1].
	//
	//                          b=F       b=U       b=T
	andTable = [3][3]Trit{
		/* a=F */ {False, False, False},
		/* a=U */ {False, Unknown, Unknown},
		/* a=T */ {False, Unknown, True},
	}

	orTable = [3][3]Trit{
		/* a=F */ {False, Unknown, True},
		/* a=U */ {Unknown, Unknown, True},
		/* a=T */ {True, True, True},
	}

	xorTable = [3][3]Trit{
		/* a=F */ {False, Unknown, True},
		/* a=U */ {Unknown, Unknown, Unknown},
		/* a=T */ {True, Unknown, False},
	}

	impTable = [3][3]Trit{
		/* a=F */ {True, True, True},
		/* a=U */ {Unknown, True, True},
		/* a=T */ {False, Unknown, True},
	}

	eqTable = [3][3]Trit{
		/* a=F */ {True, Unknown, False},
		/* a=U */ {Unknown, Unknown, Unknown},
		/* a=T */ {False, Unknown, True},
	}
)

// Not performs a logical NOT operation on a Trit value and returns the result.
// This function applies the following rules based on the truth table for NOT:
//   - Not(False)   => True
//   - Not(Unknown) => Unknown
//   - Not(True)    => False
//
// Example usage:
//
//	t := trit.True
//	result := t.Not()
//	fmt.Println(result.String()) // Output: False
func (t Trit) Not() Trit {
	return notTable[t.Val()+1]
}

// Ma performs a logical MA (Modus Ponens Absorption) operation on a Trit
// value and returns the result. This function applies the following rules
// based on the truth table for MA:
//   - Ma(False)   => False
//   - Ma(Unknown) => True
//   - Ma(True)    => True
//
// Example usage:
//
//	a := trit.True
//	result := a.Ma()
//	fmt.Println(result.String()) // Output: True
func (t Trit) Ma() Trit {
	if t.Val() == False {
		return False
	}

	return True
}

// La performs a logical LA (Law of Absorption) operation on a Trit value
// and returns the result. This function applies the following rules based
// on the truth table for LA:
//   - La(False)   => False
//   - La(Unknown) => False
//   - La(True)    => True
//
// Example usage:
//
//	a := trit.True
//	result := a.La()
//	fmt.Println(result.String()) // Output: True
func (t Trit) La() Trit {
	if t.Val() == True {
		return True
	}

	return False
}

// Ia performs a logical IA (Implication Absorption) operation on a Trit
// values and returns the result. This function applies the following
// rules based on the truth table for IA:
//   - Ia(False)   => False
//   - Ia(Unknown) => True
//   - Ia(True)    => False
//
// Example usage:
//
//	a := trit.True
//	result := a.Ia()
//	fmt.Println(result.String()) // Output: False
func (t Trit) Ia() Trit {
	if t.Val() == Unknown {
		return True
	}

	return False
}

// And performs a logical AND operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for AND:
//   - And(False, False)     => False
//   - And(False, Unknown)   => False
//   - And(False, True)      => False
//   - And(Unknown, False)   => False
//   - And(Unknown, Unknown) => Unknown
//   - And(Unknown, True)    => Unknown
//   - And(True, False)      => False
//   - And(True, Unknown)    => Unknown
//   - And(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.Unknown
//	result := a.And(b)
//	fmt.Println(result.String()) // Output: Unknown
func (t Trit) And(trit Trit) Trit {
	return andTable[t.Val()+1][trit.Val()+1]
}

// Or performs a logical OR operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for OR:
//   - Or(False, False)     => False
//   - Or(False, Unknown)   => Unknown
//   - Or(False, True)      => True
//   - Or(Unknown, False)   => Unknown
//   - Or(Unknown, Unknown) => Unknown
//   - Or(Unknown, True)    => True
//   - Or(True, False)      => True
//   - Or(True, Unknown)    => True
//   - Or(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Or(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Or(trit Trit) Trit {
	return orTable[t.Val()+1][trit.Val()+1]
}

// Xor performs a logical XOR operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for XOR:
//   - Xor(False, False)     => False
//   - Xor(False, Unknown)   => Unknown
//   - Xor(False, True)      => True
//   - Xor(Unknown, False)   => Unknown
//   - Xor(Unknown, Unknown) => Unknown
//   - Xor(Unknown, True)    => Unknown
//   - Xor(True, False)      => True
//   - Xor(True, Unknown)    => Unknown
//   - Xor(True, True)       => False
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Xor(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Xor(trit Trit) Trit {
	return xorTable[t.Val()+1][trit.Val()+1]
}

// Nand performs a logical NAND operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for NAND:
//   - Nand(False, False)     => True
//   - Nand(False, Unknown)   => True
//   - Nand(False, True)      => True
//   - Nand(Unknown, False)   => True
//   - Nand(Unknown, Unknown) => Unknown
//   - Nand(Unknown, True)    => Unknown
//   - Nand(True, False)      => True
//   - Nand(True, Unknown)    => Unknown
//   - Nand(True, True)       => False
//
// Example usage:
//
//	a := trit.True
//	b := trit.Unknown
//	result := a.Nand(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Nand(trit Trit) Trit {
	return t.And(trit).Not()
}

// Nor performs a logical NOR operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for NOR:
//   - Nor(False, False)     => True
//   - Nor(False, Unknown)   => Unknown
//   - Nor(False, True)      => False
//   - Nor(Unknown, False)   => Unknown
//   - Nor(Unknown, Unknown) => Unknown
//   - Nor(Unknown, True)    => False
//   - Nor(True, False)      => False
//   - Nor(True, Unknown)    => False
//   - Nor(True, True)       => False
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Nor(b)
//	fmt.Println(result.String()) // Output: False
func (t Trit) Nor(trit Trit) Trit {
	return t.Or(trit).Not()
}

// Nxor performs a logical XNOR operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for XNOR:
//   - Nxor(False, False)     => True
//   - Nxor(False, Unknown)   => Unknown
//   - Nxor(False, True)      => False
//   - Nxor(Unknown, False)   => Unknown
//   - Nxor(Unknown, Unknown) => Unknown
//   - Nxor(Unknown, True)    => Unknown
//   - Nxor(True, False)      => False
//   - Nxor(True, Unknown)    => Unknown
//   - Nxor(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Nxor(b)
//	fmt.Println(result.String()) // Output: False
func (t Trit) Nxor(trit Trit) Trit {
	return t.Xor(trit).Not()
}

// Min performs a logical MIN operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for MIN:
//   - Min(False, False)     => False
//   - Min(False, Unknown)   => False
//   - Min(False, True)      => False
//   - Min(Unknown, False)   => False
//   - Min(Unknown, Unknown) => Unknown
//   - Min(Unknown, True)    => Unknown
//   - Min(True, False)      => False
//   - Min(True, Unknown)    => Unknown
//   - Min(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Min(b)
//	fmt.Println(result.String()) // Output: False
func (t Trit) Min(trit Trit) Trit {
	return t.And(trit)
}

// Max performs a logical MAX operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for MAX:
//   - Max(False, False)     => False
//   - Max(False, Unknown)   => Unknown
//   - Max(False, True)      => True
//   - Max(Unknown, False)   => Unknown
//   - Max(Unknown, Unknown) => Unknown
//   - Max(Unknown, True)    => True
//   - Max(True, False)      => True
//   - Max(True, Unknown)    => True
//   - Max(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Max(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Max(trit Trit) Trit {
	return t.Or(trit)
}

// Imp performs a logical IMP operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for IMP:
//   - Imp(False, False)     => True
//   - Imp(False, Unknown)   => True
//   - Imp(False, True)      => True
//   - Imp(Unknown, False)   => Unknown
//   - Imp(Unknown, Unknown) => True
//   - Imp(Unknown, True)    => True
//   - Imp(True, False)      => False
//   - Imp(True, Unknown)    => Unknown
//   - Imp(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Imp(b)
//	fmt.Println(result.String()) // Output: False
func (t Trit) Imp(trit Trit) Trit {
	return impTable[t.Val()+1][trit.Val()+1]
}

// Nimp performs a logical NIMP operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for NIMP:
//   - Nimp(False, False)     => False
//   - Nimp(False, Unknown)   => False
//   - Nimp(False, True)      => False
//   - Nimp(Unknown, False)   => Unknown
//   - Nimp(Unknown, Unknown) => False
//   - Nimp(Unknown, True)    => False
//   - Nimp(True, False)      => True
//   - Nimp(True, Unknown)    => Unknown
//   - Nimp(True, True)       => False
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Nimp(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Nimp(trit Trit) Trit {
	return t.Imp(trit).Not()
}

// Eq performs a logical EQ operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for EQ:
//   - Eq(False, False)     => True
//   - Eq(False, Unknown)   => Unknown
//   - Eq(False, True)      => False
//   - Eq(Unknown, False)   => Unknown
//   - Eq(Unknown, Unknown) => Unknown
//   - Eq(Unknown, True)    => Unknown
//   - Eq(True, False)      => False
//   - Eq(True, Unknown)    => Unknown
//   - Eq(True, True)       => True
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Eq(b)
//	fmt.Println(result.String()) // Output: False
//
// Equivalence (EQ): Also known as "if and only if" or "iff".
// It's True if both Trit are the same (either both True or both False),
// and False if they are different.
func (t Trit) Eq(trit Trit) Trit {
	return eqTable[t.Val()+1][trit.Val()+1]
}

// Neq performs a logical NEQ operation between two Trit values and returns
// the result. This function applies the following rules based on the truth
// table for NEQ:
//   - Neq(False, False)     => False
//   - Neq(False, Unknown)   => Unknown
//   - Neq(False, True)      => True
//   - Neq(Unknown, False)   => Unknown
//   - Neq(Unknown, Unknown) => Unknown
//   - Neq(Unknown, True)    => Unknown
//   - Neq(True, False)      => True
//   - Neq(True, Unknown)    => Unknown
//   - Neq(True, True)       => False
//
// Example usage:
//
//	a := trit.True
//	b := trit.False
//	result := a.Neq(b)
//	fmt.Println(result.String()) // Output: True
func (t Trit) Neq(trit Trit) Trit {
	return t.Eq(trit).Not()
}

// CanBeBool checks if the value can be converted to bool.
// Returns true only if the value is True or False.
func (t Trit) CanBeBool() bool {
	return !t.IsUnknown()
}

// ToBool converts Trit to bool.
// Returns (false, ErrUnknownValue) if the value is Unknown.
func (t Trit) ToBool() (bool, error) {
	if !t.CanBeBool() {
		return false, ErrUnknownValue
	}
	return t.IsTrue(), nil
}

// MarshalJSON implements the json.Marshaler interface.
// Unknown is converted to null, True to true, False to false.
func (t Trit) MarshalJSON() ([]byte, error) {
	if t.IsUnknown() {
		return []byte("null"), nil
	}
	return json.Marshal(t.IsTrue())
}

// UnmarshalJSON implements the json.Unmarshaler interface.
//
// It accepts three JSON shapes, mirroring the "tolerant" nature of the type:
//   - null           -> Unknown
//   - true / false   -> True / False
//   - a JSON number  -> sign-based: positive -> True, negative -> False,
//     zero -> Unknown
func (t *Trit) UnmarshalJSON(data []byte) error {
	s := strings.TrimSpace(string(data))
	if s == "null" {
		*t = Unknown
		return nil
	}

	var b bool
	if err := json.Unmarshal(data, &b); err == nil {
		if b {
			*t = True
		} else {
			*t = False
		}
		return nil
	}

	var n float64
	if err := json.Unmarshal(data, &n); err == nil {
		*t = fromFloat(n)
		return nil
	}

	return fmt.Errorf("%w: %s", ErrInvalidTrit, s)
}

// MarshalText implements the encoding.TextMarshaler interface, producing
// "True", "False" or "Unknown". This enables Trit values to be used with
// text-based encoders (flags, YAML, TOML, CSV, map keys, etc.).
func (t Trit) MarshalText() ([]byte, error) {
	return []byte(t.String()), nil
}

// UnmarshalText implements the encoding.TextUnmarshaler interface. It accepts
// any value understood by ParseTrit (case-insensitive, whitespace-trimmed).
func (t *Trit) UnmarshalText(data []byte) error {
	v, err := ParseTrit(string(data))
	if err != nil {
		return err
	}

	*t = v
	return nil
}

// ParseTrit parses a textual representation of a Trit. Parsing is
// case-insensitive and ignores surrounding whitespace. The following tokens
// are recognized:
//
//   - True:    "true", "t", "yes", "y", "on", "1"
//   - False:   "false", "f", "no", "n", "off", "-1"
//   - Unknown: "unknown", "u", "maybe", "null", "nil", "none", "0", ""
//
// Any other value returns ErrInvalidTrit.
//
// Example usage:
//
//	v, _ := trit.ParseTrit("maybe")
//	fmt.Println(v.String()) // Output: Unknown
func ParseTrit(s string) (Trit, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "true", "t", "yes", "y", "on", "1":
		return True, nil
	case "false", "f", "no", "n", "off", "-1":
		return False, nil
	case "unknown", "u", "maybe", "null", "nil", "none", "0", "":
		return Unknown, nil
	}

	return Unknown, fmt.Errorf("%w: %q", ErrInvalidTrit, s)
}

// Compare compares two Trit values using the natural ordering
// False < Unknown < True. It returns -1 if t sorts before o, +1 if it sorts
// after, and 0 if they are equal. Non-canonical values are normalized first,
// so Compare is consistent with Val. The signature matches the cmp.Compare
// convention, so it can drive slices.SortFunc over a []Trit.
func (t Trit) Compare(o Trit) int {
	a, b := t.Val(), o.Val()
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	default:
		return 0
	}
}

// Value implements the driver.Valuer interface for database/sql. Unknown maps
// to a SQL NULL, while True and False map to the boolean true and false. This
// makes Trit a natural fit for nullable boolean columns.
func (t Trit) Value() (driver.Value, error) {
	if t.IsUnknown() {
		return nil, nil
	}

	return t.IsTrue(), nil
}

// Scan implements the sql.Scanner interface for database/sql. It accepts the
// driver value kinds and maps them onto a Trit:
//   - nil            -> Unknown (SQL NULL)
//   - bool           -> True / False
//   - integer/float  -> sign-based (see Set)
//   - string/[]byte  -> parsed via ParseTrit
//
// Unrecognized source types return ErrInvalidTrit.
//
// Value writes a known Trit as a boolean, so the column must give a boolean
// back for the pair to round-trip. A database that keeps booleans as the
// integers 0 and 1 returns False as the integer 0, and an integer is read by
// its sign: 0 is Unknown. On such a database keep the Trit in an integer
// column and write Int() to it (-1, 0, 1), which Scan reads back exactly.
func (t *Trit) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*t = Unknown
	case bool:
		if v {
			*t = True
		} else {
			*t = False
		}
	case int64:
		*t = fromInt(v)
	case float64:
		*t = fromFloat(v)
	case []byte:
		parsed, err := ParseTrit(string(v))
		if err != nil {
			return err
		}
		*t = parsed
	case string:
		parsed, err := ParseTrit(v)
		if err != nil {
			return err
		}
		*t = parsed
	default:
		return fmt.Errorf("%w: unsupported source type %T", ErrInvalidTrit, src)
	}

	return nil
}
