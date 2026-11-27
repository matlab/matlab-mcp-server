// Copyright 2026 The MathWorks, Inc.

//go:build windows

package filepermissions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

// mockTrustedSIDs supplies a fixed current-user SID without querying the process token.
func mockTrustedSIDs(t *testing.T) map[string]bool {
	t.Helper()

	sid, err := windows.StringToSid("S-1-5-21-100-200-300-1000")
	require.NoError(t, err)
	return trustedSIDs(&windows.Tokenuser{User: windows.SIDAndAttributes{Sid: sid}})
}

func TestHasUserOnlyAccess(t *testing.T) {
	const userACE = "(A;;GA;;;S-1-5-21-100-200-300-1000)"
	const systemACE = "(A;;GA;;;SY)"
	const administratorsACE = "(A;;GA;;;BA)"
	const trustedACEs = userACE + systemACE + administratorsACE

	tests := []struct {
		name     string
		sddl     string
		expected bool
	}{
		{name: "the three MATLAB ACEs are accepted", sddl: "D:P" + trustedACEs, expected: true},
		{name: "an inherited DACL is rejected", sddl: "D:" + trustedACEs},
		{name: "an extra allowed SID is rejected", sddl: "D:P" + trustedACEs + "(A;;GR;;;BU)"},
		{name: "a deny ACE for an extra SID is accepted", sddl: "D:P(D;;GA;;;BU)" + trustedACEs, expected: true},
		{name: "a missing current user is rejected", sddl: "D:P" + systemACE + administratorsACE},
		{name: "a missing SYSTEM is rejected", sddl: "D:P" + userACE + administratorsACE},
		{name: "a missing Administrators is rejected", sddl: "D:P" + userACE + systemACE},
		{name: "an empty DACL is rejected", sddl: "D:P"},
		{name: "a NULL DACL is rejected", sddl: "D:NO_ACCESS_CONTROL"},
		{name: "an object ACE is rejected", sddl: "D:P" + trustedACEs + "(OA;;GA;00000000-0000-0000-0000-000000000001;;BU)"},
		{name: "duplicate trusted ACEs are accepted", sddl: "D:P" + trustedACEs + userACE, expected: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange: the descriptor is built entirely in memory.
			sd, err := windows.SecurityDescriptorFromString(tt.sddl)
			require.NoError(t, err)
			trusted := mockTrustedSIDs(t)
			protected, entries, ok, err := allowEntriesFromDescriptor(sd)
			require.NoError(t, err)

			// Act
			userOnly := hasUserOnlyAccess(protected, entries, ok, trusted)

			// Assert
			assert.Equal(t, tt.expected, userOnly)
		})
	}
}

func TestHasTrustedOwner(t *testing.T) {
	tests := []struct {
		name     string
		sddl     string
		expected bool
	}{
		{name: "the current user is accepted", sddl: "O:S-1-5-21-100-200-300-1000", expected: true},
		{name: "SYSTEM is accepted", sddl: "O:SY", expected: true},
		{name: "Administrators is accepted", sddl: "O:BA", expected: true},
		{name: "another user is rejected", sddl: "O:S-1-5-21-100-200-300-1001"},
		{name: "Users is rejected", sddl: "O:BU"},
		{name: "Everyone is rejected", sddl: "O:WD"},
		{name: "a missing owner is rejected", sddl: "D:P"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange: the descriptor is built entirely in memory.
			sd, err := windows.SecurityDescriptorFromString(tt.sddl)
			require.NoError(t, err)
			trusted := mockTrustedSIDs(t)

			// Act
			trustedOwner, err := hasTrustedOwner(sd, trusted)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, tt.expected, trustedOwner)
		})
	}
}

func TestHasNoUntrustedWriteAccess(t *testing.T) {
	const trustedACEs = "(A;;GA;;;S-1-5-21-100-200-300-1000)(A;;GA;;;SY)(A;;GA;;;BA)"
	tests := []struct {
		name     string
		sddl     string
		expected bool
	}{
		{name: "the three MATLAB ACEs are accepted", sddl: "D:P" + trustedACEs, expected: true},
		{name: "an inherited DACL without extra writers is accepted", sddl: "D:" + trustedACEs, expected: true},
		{name: "read access for an extra SID is accepted", sddl: "D:P" + trustedACEs + "(A;;GR;;;BU)", expected: true},
		{name: "denied write access for an extra SID is accepted", sddl: "D:P(D;;GA;;;BU)" + trustedACEs, expected: true},
		{name: "full control for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;GA;;;BU)"},
		{name: "generic write for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;GW;;;BU)"},
		{name: "write data for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x2;;;BU)"},
		{name: "append data for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x4;;;BU)"},
		{name: "write extended attributes for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x10;;;BU)"},
		{name: "write attributes for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x100;;;BU)"},
		{name: "delete for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x10000;;;BU)"},
		{name: "change permissions for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x40000;;;BU)"},
		{name: "change ownership for an extra SID is rejected", sddl: "D:P" + trustedACEs + "(A;;0x80000;;;BU)"},
		{name: "an empty DACL is accepted", sddl: "D:P", expected: true},
		{name: "a NULL DACL is rejected", sddl: "D:NO_ACCESS_CONTROL"},
		{name: "an object ACE is rejected", sddl: "D:P" + trustedACEs + "(OA;;GA;00000000-0000-0000-0000-000000000001;;BU)"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange: the descriptor is built entirely in memory.
			sd, err := windows.SecurityDescriptorFromString(tt.sddl)
			require.NoError(t, err)
			trusted := mockTrustedSIDs(t)
			_, entries, ok, err := allowEntriesFromDescriptor(sd)
			require.NoError(t, err)

			// Act
			notWritable := hasNoUntrustedWriteAccess(entries, ok, trusted)

			// Assert
			assert.Equal(t, tt.expected, notWritable)
		})
	}
}

func TestAllowEntriesFromDescriptor(t *testing.T) {
	// Arrange: a deny ACE must be ignored, while allow ACEs keep their SID and mask.
	sd, err := windows.SecurityDescriptorFromString("D:P(D;;GA;;;BU)(A;;GR;;;BU)(A;;GA;;;SY)")
	require.NoError(t, err)

	// Act
	protected, entries, ok, err := allowEntriesFromDescriptor(sd)

	// Assert
	require.NoError(t, err)
	assert.True(t, protected)
	assert.True(t, ok)
	assert.Equal(t, []allowEntry{
		{sid: "S-1-5-32-545", mask: windows.GENERIC_READ},
		{sid: "S-1-5-18", mask: windows.GENERIC_ALL},
	}, entries)
}
