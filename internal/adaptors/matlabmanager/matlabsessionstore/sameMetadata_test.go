// Copyright 2026 The MathWorks, Inc.

package matlabsessionstore

import (
	"reflect"
	"testing"
	"time"

	"github.com/matlab/matlab-mcp-server/internal/entities"
	"github.com/stretchr/testify/assert"
)

// TestSameMetadata_FieldsAreTheOnesCompared fails when SessionMetadata gains or loses a field.
// Update sameMetadata and this list together.
func TestSameMetadata_FieldsAreTheOnesCompared(t *testing.T) {
	// Arrange
	expected := []string{
		"SessionType",
		"InstanceID",
		"Fingerprint",
		"ModifiedTime",
		"Version",
		"DirectoryMappings",
		"NetworkAllowList",
	}

	// Act
	metadataType := reflect.TypeOf(entities.SessionMetadata{})
	fields := make([]string, 0, metadataType.NumField())
	for i := range metadataType.NumField() {
		fields = append(fields, metadataType.Field(i).Name)
	}

	// Assert
	assert.Equal(t, expected, fields, "SessionMetadata changed: update sameMetadata and this test")
}

// TestSameMetadata_EveryFieldMakesMetadataDiffer changes each field on its own and checks that
// sameMetadata reports a difference. A field that sameMetadata ignores fails here.
func TestSameMetadata_EveryFieldMakesMetadataDiffer(t *testing.T) {
	base := entities.SessionMetadata{}
	assert.True(t, sameMetadata(base, base), "identical metadata must match")

	metadataType := reflect.TypeOf(base)
	for i := range metadataType.NumField() {
		name := metadataType.Field(i).Name
		t.Run(name, func(t *testing.T) {
			// Arrange
			changed := base
			mutateField(t, reflect.ValueOf(&changed).Elem().Field(i))

			// Act
			same := sameMetadata(base, changed)

			// Assert
			assert.False(t, same, "changing %s must make the metadata differ", name)
		})
	}
}

// mutateField changes a field to a different value of its type. An unsupported type fails the
// test, so a new field type must be added here before it can be checked.
func mutateField(t *testing.T, field reflect.Value) {
	t.Helper()

	switch {
	case field.Type() == reflect.TypeOf(time.Time{}):
		field.Set(reflect.ValueOf(field.Interface().(time.Time).Add(time.Second)))
	case field.Kind() == reflect.String:
		field.SetString(field.String() + "-changed")
	case field.Kind() == reflect.Int:
		field.SetInt(field.Int() + 1)
	case field.Kind() == reflect.Uint64:
		field.SetUint(field.Uint() + 1)
	case field.Kind() == reflect.Slice:
		// Appending a zero element changes the length, so the slices differ.
		field.Set(reflect.Append(field, reflect.Zero(field.Type().Elem())))
	default:
		t.Fatalf("no mutation for field type %s; add one to mutateField", field.Type())
	}
}
