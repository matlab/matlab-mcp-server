// Copyright 2026 The MathWorks, Inc.

//go:build windows

package sessiondetails

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func securityDescriptorOwnedBy(t *testing.T, owner string, userSID *windows.SID) *windows.SECURITY_DESCRIPTOR {
	t.Helper()

	sddl := fmt.Sprintf("O:%sD:P(A;;FA;;;%s)(A;;FA;;;SY)(A;;FA;;;BA)", owner, userSID.String())
	securityDescriptor, err := windows.SecurityDescriptorFromString(sddl)
	require.NoError(t, err)
	return securityDescriptor
}

func TestAssertFileSecure_WindowsOwners_TrustedOwnerIsAccepted(t *testing.T) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	require.NoError(t, err)
	tests := []struct {
		name  string
		owner string
	}{
		{name: "current user", owner: user.User.Sid.String()},
		{name: "SYSTEM", owner: "SY"},
		{name: "Administrators", owner: "BA"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			securityDescriptor := securityDescriptorOwnedBy(t, tt.owner, user.User.Sid)

			// Act
			err := assertFileSecurityDescriptor(securityDescriptor, user.User.Sid)

			// Assert
			require.NoError(t, err)
		})
	}
}

func TestAssertFileSecure_WindowsOwners_UsersOwnerIsRejected(t *testing.T) {
	// Arrange
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	require.NoError(t, err)
	securityDescriptor := securityDescriptorOwnedBy(t, "BU", user.User.Sid)

	// Act
	err = assertFileSecurityDescriptor(securityDescriptor, user.User.Sid)

	// Assert
	require.ErrorContains(t, err, "owner is not a trusted user: S-1-5-32-545")
}
