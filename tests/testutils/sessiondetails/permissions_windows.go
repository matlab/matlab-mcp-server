// Copyright 2026 The MathWorks, Inc.

//go:build windows

package sessiondetails

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

func ensureFileSecure(path string) error {
	return ensurePathSecure(path, false)
}

func ensureFolderSecure(path string) error {
	return ensurePathSecure(path, true)
}

// ensurePathSecure replaces inherited permissions with MATLAB's three trusted ACEs.
func ensurePathSecure(path string, isDir bool) error {
	currentToken := windows.GetCurrentProcessToken()
	user, err := currentToken.GetTokenUser()
	if err != nil {
		return fmt.Errorf("failed to get current process token user: %w", err)
	}

	if user == nil || user.User.Sid == nil {
		return fmt.Errorf("current process token user SID is missing")
	}

	systemSID, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
	if err != nil {
		return fmt.Errorf("failed to get SYSTEM SID: %w", err)
	}
	administratorsSID, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return fmt.Errorf("failed to get Administrators SID: %w", err)
	}

	inheritance := uint32(windows.NO_INHERITANCE)
	if isDir {
		// MATLAB uses OICI on folders: children inherit the three trusted grants.
		inheritance = windows.SUB_CONTAINERS_AND_OBJECTS_INHERIT
	}
	entries := make([]windows.EXPLICIT_ACCESS, 0, 3)
	for _, sid := range []*windows.SID{user.User.Sid, systemSID, administratorsSID} {
		entries = append(entries, windows.EXPLICIT_ACCESS{
			AccessPermissions: windows.GENERIC_ALL,
			AccessMode:        windows.SET_ACCESS,
			Inheritance:       inheritance,
			Trustee: windows.TRUSTEE{
				TrusteeForm:  windows.TRUSTEE_IS_SID,
				TrusteeType:  windows.TRUSTEE_IS_UNKNOWN,
				TrusteeValue: windows.TrusteeValueFromSID(sid),
			},
		})
	}

	acl, err := windows.ACLFromEntries(entries, nil)
	if err != nil {
		return fmt.Errorf("failed to build ACL for session details path: %w", err)
	}

	if err := windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	); err != nil {
		return fmt.Errorf("failed to set security info on session details path: %w", err)
	}

	return nil
}

func AssertFileSecure(path string) error {
	securityDescriptor, err := windows.GetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION,
	)
	if err != nil {
		return fmt.Errorf("failed to get owner security info: %w", err)
	}

	currentToken := windows.GetCurrentProcessToken()
	user, err := currentToken.GetTokenUser()
	if err != nil {
		return fmt.Errorf("failed to get current process token user: %w", err)
	}

	if user == nil || user.User.Sid == nil {
		return fmt.Errorf("current process token user SID is missing")
	}
	return assertFileSecurityDescriptor(securityDescriptor, user.User.Sid)
}

func assertFileSecurityDescriptor(securityDescriptor *windows.SECURITY_DESCRIPTOR, userSID *windows.SID) error {
	owner, _, err := securityDescriptor.Owner()
	if err != nil {
		return fmt.Errorf("failed to read owner SID: %w", err)
	}
	if owner == nil {
		return fmt.Errorf("owner SID is missing")
	}
	trusted := map[string]bool{
		userSID.String(): true,
		"S-1-5-18":       true,
		"S-1-5-32-544":   true,
	}
	if !trusted[owner.String()] {
		return fmt.Errorf("session details file owner is not a trusted user: %s", owner.String())
	}
	control, _, err := securityDescriptor.Control()
	if err != nil {
		return fmt.Errorf("failed to read security descriptor control: %w", err)
	}
	if control&windows.SE_DACL_PROTECTED == 0 {
		return fmt.Errorf("session details file DACL allows inheritance")
	}

	dacl, _, err := securityDescriptor.DACL()
	if err != nil {
		return fmt.Errorf("failed to read DACL: %w", err)
	}

	if dacl == nil {
		return fmt.Errorf("session details file DACL is missing")
	}

	if int(dacl.AceCount) != len(trusted) {
		return fmt.Errorf("expected exactly three trusted ACEs, got %d", dacl.AceCount)
	}
	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return fmt.Errorf("failed to read ACE from DACL: %w", err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE {
			return fmt.Errorf("unexpected ACE type %d in DACL", ace.Header.AceType)
		}
		aceSID := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // Required to extract SID from ACCESS_ALLOWED_ACE
		if !trusted[aceSID.String()] {
			return fmt.Errorf("DACL ACE targets an unexpected or duplicate SID: %s", aceSID.String())
		}
		delete(trusted, aceSID.String())
	}

	return nil
}

func ExposeToOtherUsers(path string) error {
	usersSID, err := windows.CreateWellKnownSid(windows.WinBuiltinUsersSid)
	if err != nil {
		return fmt.Errorf("failed to get Users SID: %w", err)
	}

	securityDescriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("failed to get security info: %w", err)
	}
	dacl, _, err := securityDescriptor.DACL()
	if err != nil {
		return fmt.Errorf("failed to read DACL: %w", err)
	}

	acl, err := windows.ACLFromEntries([]windows.EXPLICIT_ACCESS{{
		AccessPermissions: windows.GENERIC_READ,
		AccessMode:        windows.GRANT_ACCESS,
		Inheritance:       windows.NO_INHERITANCE,
		Trustee: windows.TRUSTEE{
			TrusteeForm:  windows.TRUSTEE_IS_SID,
			TrusteeType:  windows.TRUSTEE_IS_UNKNOWN,
			TrusteeValue: windows.TrusteeValueFromSID(usersSID),
		},
	}}, dacl)
	if err != nil {
		return fmt.Errorf("failed to build ACL: %w", err)
	}

	if err := windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil,
		nil,
		acl,
		nil,
	); err != nil {
		return fmt.Errorf("failed to set security info: %w", err)
	}
	return nil
}
