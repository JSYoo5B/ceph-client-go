package builder

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// CephArgumentType reads and writes one field in a command.
type CephArgumentType interface {
	TypeName() string
	Name() string
	Set(map[string]any, any) error
	Validate(map[string]any) error
}

// CephScalarArgumentType converts input and checks already converted values.
type CephScalarArgumentType interface {
	CephArgumentType
	Convert(any) (any, error)
	Check(any) error
}

// CephMultiArgumentType accepts additional positional values.
type CephMultiArgumentType interface {
	Append(map[string]any, any) error
}

// Type names as advertised by Ceph command descriptions.
const (
	CephTypeBool       = "CephBool"
	CephTypeChoices    = "CephChoices"
	CephTypeEntityAddr = "CephEntityAddr"
	CephTypeFilePath   = "CephFilepath"
	CephTypeFloat      = "CephFloat"
	CephTypeFragment   = "CephFragment"
	CephTypeInt        = "CephInt"
	CephTypeIPAddr     = "CephIPAddr"
	CephTypeName       = "CephName"
	CephTypeObjectName = "CephObjectname"
	CephTypeOSDName    = "CephOsdName"
	CephTypePGID       = "CephPgid"
	CephTypePoolName   = "CephPoolname"
	CephTypeSocketPath = "CephSocketpath"
	CephTypeString     = "CephString"
	CephTypeUUID       = "CephUUID"
)

// BindArgumentType selects a scalar or repeated binding. Unsupported types
// can be supplied through Builder.Values or a custom Builder.GetType.
func BindArgumentType(v *SignatureVar) CephArgumentType {
	var scalar CephScalarArgumentType
	switch v.Type {
	case CephTypeString:
		scalar = &CephString{v}
	case CephTypeBool:
		scalar = &CephBool{v}
	case CephTypeChoices:
		scalar = &CephChoices{v}
	case CephTypeFloat:
		scalar = &CephFloat{v}
	case CephTypeInt:
		scalar = &CephInt{v}
	case CephTypePGID:
		scalar = &CephPGID{CephString{v}}
	case CephTypeOSDName:
		scalar = &CephOSDName{CephString{v}}
	case CephTypeObjectName:
		scalar = &CephObjectName{CephString{v}}
	case CephTypePoolName:
		scalar = &CephPoolName{CephString{v}}
	default:
		return &CephUnknownType{v}
	}
	if v.Repeat == "N" {
		return &CephRepeatedArg{scalar, v}
	}
	return scalar
}

func assign(a CephScalarArgumentType, values map[string]any, input any) error {
	value, err := a.Convert(input)
	if err == nil {
		values[a.Name()] = value
	}
	return err
}

func validate(v *SignatureVar, values map[string]any, check func(any) error) error {
	value, ok := values[v.Name]
	if ok {
		return check(value)
	}
	if v.Required() {
		return fmt.Errorf("missing required arg: %s", v.Name)
	}
	return nil
}

// Choices returns the permitted strings as a fresh set.
func (a *CephChoices) Choices() map[string]bool {
	set := make(map[string]bool)
	for value := range strings.SplitSeq(a.sv.Choices, "|") {
		set[value] = true
	}
	return set
}

func text(value any) (any, error) {
	switch x := value.(type) {
	case string:
		return x, nil
	case fmt.Stringer:
		return x.String(), nil
	default:
		return "", fmt.Errorf("not a string: %T", value)
	}
}

// CephChoices accepts a string selected from a fixed set.
type CephChoices struct{ sv *SignatureVar }

// TypeName identifies the Ceph argument type.
func (*CephChoices) TypeName() string { return CephTypeChoices }

// Name returns the command field name.
func (a *CephChoices) Name() string { return a.sv.Name }

// Convert parses a value for this argument.
func (a *CephChoices) Convert(x any) (any, error) {
	value, err := text(x)
	if err != nil {
		return "", err
	}
	if err := a.Check(value); err != nil {
		return "", err
	}
	return value, nil
}

// Check verifies the stored value without conversion.
func (a *CephChoices) Check(x any) error {
	switch x.(type) {
	case string:
		if !a.Choices()[x.(string)] {
			return fmt.Errorf("invalid choice for %s", a.Name())
		}
		return nil
	}
	return fmt.Errorf("expected a string for %s at %s, got %T", a.TypeName(), a.Name(), x)
}

// Set converts and stores a value on success.
func (a *CephChoices) Set(values map[string]any, x any) error { return assign(a, values, x) }

// Validate checks presence and type in the command.
func (a *CephChoices) Validate(values map[string]any) error { return validate(a.sv, values, a.Check) }

// CephString accepts text or a fmt.Stringer.
type CephString struct{ sv *SignatureVar }

// TypeName identifies the Ceph argument type.
func (*CephString) TypeName() string { return CephTypeString }

// Name returns the command field name.
func (a *CephString) Name() string { return a.sv.Name }

// Convert parses a value for this argument.
func (a *CephString) Convert(x any) (any, error) { return text(x) }

// Check verifies the stored value without conversion.
func (a *CephString) Check(x any) error {
	switch x.(type) {
	case string:
		return nil
	}
	return fmt.Errorf("expected a string for %s at %s, got %T", a.TypeName(), a.Name(), x)
}

// Set converts and stores a value on success.
func (a *CephString) Set(values map[string]any, x any) error { return assign(a, values, x) }

// Validate checks presence and type in the command.
func (a *CephString) Validate(values map[string]any) error { return validate(a.sv, values, a.Check) }

// CephBool accepts a boolean.
type CephBool struct{ sv *SignatureVar }

// TypeName identifies the Ceph argument type.
func (*CephBool) TypeName() string { return CephTypeBool }

// Name returns the command field name.
func (a *CephBool) Name() string { return a.sv.Name }

// Convert parses a value for this argument.
func (a *CephBool) Convert(x any) (any, error) {
	if s, ok := x.(string); ok {
		return strconv.ParseBool(s)
	}
	if err := a.Check(x); err != nil {
		return "", err
	}
	return x, nil
}

// Check verifies the stored value without conversion.
func (a *CephBool) Check(x any) error {
	switch x.(type) {
	case bool:
		return nil
	}
	return fmt.Errorf("expected %s at %s, got %T", a.TypeName(), a.Name(), x)
}

// Set converts and stores a value on success.
func (a *CephBool) Set(values map[string]any, x any) error { return assign(a, values, x) }

// Validate checks presence and type in the command.
func (a *CephBool) Validate(values map[string]any) error { return validate(a.sv, values, a.Check) }

// CephInt accepts a decimal integer.
type CephInt struct{ sv *SignatureVar }

// TypeName identifies the Ceph argument type.
func (*CephInt) TypeName() string { return CephTypeInt }

// Name returns the command field name.
func (a *CephInt) Name() string { return a.sv.Name }

// Convert parses a value for this argument.
func (a *CephInt) Convert(x any) (any, error) {
	if s, ok := x.(string); ok {
		return strconv.ParseInt(s, 10, 64)
	}
	if err := a.Check(x); err != nil {
		return "", err
	}
	return x, nil
}

// Check verifies the stored value without conversion.
func (a *CephInt) Check(x any) error {
	switch x.(type) {
	case int, int8, int16, int32, int64, uint8, uint16, uint32, uint64:
		return nil
	}
	return fmt.Errorf("expected %s at %s, got %T", a.TypeName(), a.Name(), x)
}

// Set converts and stores a value on success.
func (a *CephInt) Set(values map[string]any, x any) error { return assign(a, values, x) }

// Validate checks presence and type in the command.
func (a *CephInt) Validate(values map[string]any) error { return validate(a.sv, values, a.Check) }

// CephFloat accepts a floating-point number.
type CephFloat struct{ sv *SignatureVar }

// TypeName identifies the Ceph argument type.
func (*CephFloat) TypeName() string { return CephTypeFloat }

// Name returns the command field name.
func (a *CephFloat) Name() string { return a.sv.Name }

// Convert parses a value for this argument.
func (a *CephFloat) Convert(x any) (any, error) {
	if s, ok := x.(string); ok {
		return strconv.ParseFloat(s, 64)
	}
	if err := a.Check(x); err != nil {
		return "", err
	}
	return x, nil
}

// Check verifies the stored value without conversion.
func (a *CephFloat) Check(x any) error {
	switch x.(type) {
	case float32, float64:
		return nil
	}
	return fmt.Errorf("expected %s at %s, got %T", a.TypeName(), a.Name(), x)
}

// Set converts and stores a value on success.
func (a *CephFloat) Set(values map[string]any, x any) error { return assign(a, values, x) }

// Validate checks presence and type in the command.
func (a *CephFloat) Validate(values map[string]any) error { return validate(a.sv, values, a.Check) }

// CephPoolName carries a pool name as text.
type CephPoolName struct{ CephString }

// TypeName identifies the Ceph argument type.
func (*CephPoolName) TypeName() string { return CephTypePoolName }

// CephObjectName carries a object name as text.
type CephObjectName struct{ CephString }

// TypeName identifies the Ceph argument type.
func (*CephObjectName) TypeName() string { return CephTypeObjectName }

// CephPGID carries a placement group ID as text.
type CephPGID struct{ CephString }

// TypeName identifies the Ceph argument type.
func (*CephPGID) TypeName() string { return CephTypePGID }

// CephOSDName carries a OSD name as text.
type CephOSDName struct{ CephString }

// TypeName identifies the Ceph argument type.
func (*CephOSDName) TypeName() string { return CephTypeOSDName }

// CephUnknownType leaves validation of unfamiliar fields to the caller.
type CephUnknownType struct{ sv *SignatureVar }

// Name returns the field name.
func (a *CephUnknownType) Name() string { return a.sv.Name }

// TypeName reports the unknown binding.
func (*CephUnknownType) TypeName() string { return "(Unknown)" }

// Set refuses conversion for an unfamiliar type.
func (a *CephUnknownType) Set(map[string]any, any) error {
	return fmt.Errorf("unsupported argument type %s", a.sv.Type)
}

// Validate allows values set directly by the caller.
func (*CephUnknownType) Validate(map[string]any) error { return nil }

// CephRepeatedArg collects converted values into a JSON array.
type CephRepeatedArg struct {
	inner CephScalarArgumentType
	sv    *SignatureVar
}

// Name returns the list field name.
func (a *CephRepeatedArg) Name() string { return a.sv.Name }

// TypeName includes the element type and repetition marker.
func (a *CephRepeatedArg) TypeName() string {
	return a.inner.TypeName() + " (Repeat: " + a.sv.Repeat + ")"
}

// Set replaces the list for slice input or appends one scalar value.
func (a *CephRepeatedArg) Set(values map[string]any, x any) error {
	list := reflect.ValueOf(x)
	if list.Kind() != reflect.Slice {
		return a.Append(values, x)
	}
	next := make([]any, list.Len())
	for i := range next {
		v, err := a.inner.Convert(list.Index(i).Interface())
		if err != nil {
			return err
		}
		next[i] = v
	}
	values[a.Name()] = next
	return nil
}

// Append converts a single value before extending the list.
func (a *CephRepeatedArg) Append(values map[string]any, x any) error {
	current, present := values[a.Name()]
	list, ok := current.([]any)
	if present && !ok {
		return fmt.Errorf("expected a slice of type []any at %s", a.Name())
	}
	v, err := a.inner.Convert(x)
	if err != nil {
		return err
	}
	values[a.Name()] = append(list, v)
	return nil
}

// Validate checks the list and each stored element.
func (a *CephRepeatedArg) Validate(values map[string]any) error {
	return validate(a.sv, values, func(x any) error {
		list, ok := x.([]any)
		if !ok {
			return fmt.Errorf("expected a slice of type []any at %s", a.Name())
		}
		for _, item := range list {
			if err := a.inner.Check(item); err != nil {
				return err
			}
		}
		return nil
	})
}
