package builder

import (
	"encoding/json"
	"fmt"
)

// CephTypeFunc binds a signature variable to its conversion and validation rules.
type CephTypeFunc func(*SignatureVar) CephArgumentType

// Builder holds a command and its mutable JSON fields. Replace GetType to
// support custom arguments. Use a separate builder for each concurrent request.
type Builder struct {
	Values      map[string]any
	Description Description
	GetType     CephTypeFunc
}

// NewBuilder prepares a command using the built-in type bindings.
func NewBuilder(d Description) *Builder {
	b := &Builder{Description: d, GetType: BindArgumentType}
	return b.Prepare()
}

// Prepare refreshes the prefix without clearing other fields.
func (b *Builder) Prepare() *Builder {
	if b.Values == nil {
		b.Values = make(map[string]any)
	}
	b.Values["prefix"] = b.Description.PrefixString()
	return b
}

// Arguments binds variables in signature order.
func (b *Builder) Arguments() []CephArgumentType {
	vars := b.Description.Variables()
	args := make([]CephArgumentType, len(vars))
	for i, v := range vars {
		args[i] = b.GetType(v)
	}
	return args
}

// ArgumentsMap indexes bound arguments by field name.
func (b *Builder) ArgumentsMap() map[string]CephArgumentType {
	result := make(map[string]CephArgumentType)
	for _, arg := range b.Arguments() {
		result[arg.Name()] = arg
	}
	return result
}

// Validate checks required fields and their stored types. Extra keys are allowed.
func (b *Builder) Validate() error {
	for _, arg := range b.Arguments() {
		if err := arg.Validate(b.Values); err != nil {
			return err
		}
	}
	return nil
}

// MarshalJSON validates the command before encoding the current fields.
func (b *Builder) MarshalJSON() ([]byte, error) {
	if err := b.Validate(); err != nil {
		return nil, err
	}
	return json.Marshal(b.Values)
}

// Apply converts positional values first, then named values. Only a final
// repeated argument consumes extra positions. Earlier assignments survive errors.
func (b *Builder) Apply(args []string, named map[string]string) error {
	if len(args) > 0 {
		fields := b.Arguments()
		for i, s := range args {
			if i < len(fields) {
				if err := fields[i].Set(b.Values, s); err != nil {
					return err
				}
			} else if len(fields) > 0 {
				if many, ok := fields[len(fields)-1].(CephMultiArgumentType); ok {
					if err := many.Append(b.Values, s); err != nil {
						return err
					}
				}
			}
		}
	}
	if len(named) > 0 {
		fields := b.ArgumentsMap()
		for name, s := range named {
			field, ok := fields[name]
			if !ok {
				return fmt.Errorf("not found: %s", name)
			}
			if err := field.Set(b.Values, s); err != nil {
				return err
			}
		}
	}
	return nil
}
