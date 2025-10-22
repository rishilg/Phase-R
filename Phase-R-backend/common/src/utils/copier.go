package utils

import (
	"errors"
	"reflect"
)

// Copy performs a deep copy of data from `from` to `to`, using an alias map for field name remapping.
//
// Parameters:
// - to: Target object (must be a pointer to a struct or slice)
// - from: Source object (struct or slice)
// - alias: Optional map for field name translation (e.g., {"OldFieldName": "NewFieldName"})
//
// Returns:
// - error if copying fails due to unsettable targets or incompatible types
func Copy(to, from any, alias map[string]string) error {
	return copyRecursive(reflect.ValueOf(to), reflect.ValueOf(from), alias)
}

// indirect dereferences pointers until it reaches the actual value.
func indirect(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v = reflect.New(v.Type().Elem())
		}
		v = v.Elem()
	}
	return v
}

// indirectToSettable dereferences and allocates any nil pointers until it reaches a settable value.
func indirectToSettable(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		v = v.Elem()
	}
	return v
}

// copyRecursive is the core recursive function that copies from one reflect.Value to another.
func copyRecursive(to, from reflect.Value, alias map[string]string) error {
	if !from.IsValid() {
		return nil
	}

	from = indirect(from)
	to = indirectToSettable(to)

	if !to.IsValid() || !to.CanSet() {
		return errors.New("target is not settable")
	}

	// Case 1: Slice-to-slice copying
	if from.Kind() == reflect.Slice && to.Kind() == reflect.Slice {
		elemType := to.Type().Elem()
		result := reflect.MakeSlice(to.Type(), 0, from.Len())

		for i := 0; i < from.Len(); i++ {
			srcElem := from.Index(i)
			dstElem := reflect.New(elemType).Elem()

			if err := copyRecursive(dstElem, srcElem, alias); err != nil {
				return err
			}

			result = reflect.Append(result, dstElem)
		}

		to.Set(result)
		return nil
	}

	// Case 2: Struct-to-struct copying
	if from.Kind() == reflect.Struct && to.Kind() == reflect.Struct {
		return copyStructFields(to, from, alias)
	}

	// Case 3: Direct assignment if types are assignable
	if from.Type().AssignableTo(to.Type()) {
		to.Set(from)
	}

	return nil
}

// copyStructFields maps and copies all exported fields from one struct to another.
func copyStructFields(to, from reflect.Value, alias map[string]string) error {
	fromType := from.Type()

	for i := 0; i < fromType.NumField(); i++ {
		fromField := fromType.Field(i)

		// Skip unexported fields
		if !fromField.IsExported() {
			continue
		}

		fromValue := from.Field(i)
		fieldName := fromField.Name

		// Apply alias if available
		if mapped, ok := alias[fieldName]; ok {
			fieldName = mapped
		}

		toField := to.FieldByName(fieldName)
		if !toField.IsValid() || !toField.CanSet() {
			continue
		}

		// If types are assignable, directly set
		if fromValue.Type().AssignableTo(toField.Type()) {
			toField.Set(fromValue)
			continue
		}

		// Recursively copy nested structures
		_ = copyRecursive(toField, fromValue, alias)
	}
	return nil
}
