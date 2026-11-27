// Copyright 2026 The MathWorks, Inc.

//go:build windows

package filepermissions

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

// Well-known SIDs matching WindowsPermissionManager.m.
const (
	systemSID         = "S-1-5-18"
	administratorsSID = "S-1-5-32-544"
)

// writeRights are the access rights that let a holder change a file or folder's contents,
// name, or permissions.
const writeRights = windows.FILE_WRITE_DATA | windows.FILE_APPEND_DATA | windows.FILE_WRITE_EA |
	windows.FILE_WRITE_ATTRIBUTES | windows.DELETE | windows.WRITE_DAC | windows.WRITE_OWNER |
	windows.GENERIC_WRITE | windows.GENERIC_ALL

// allowEntry is one access-allowed ACE from a DACL.
type allowEntry struct {
	sid  string
	mask windows.ACCESS_MASK
}

// readAllowEntries returns the protected flag and the allow entries of the DACL on path.
// ok is false when the DACL cannot be judged: it is NULL, or it holds an ACE type other
// than access-allowed or access-denied. Callback and object ACEs can also grant access.
func readAllowEntries(path string) (protected bool, entries []allowEntry, ok bool, err error) {
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return false, nil, false, err
	}

	return allowEntriesFromDescriptor(sd)
}

func allowEntriesFromDescriptor(sd *windows.SECURITY_DESCRIPTOR) (protected bool, entries []allowEntry, ok bool, err error) {
	control, _, err := sd.Control()
	if err != nil {
		return false, nil, false, err
	}

	dacl, _, err := sd.DACL()
	if err != nil {
		return false, nil, false, err
	}
	if dacl == nil {
		return false, nil, false, nil
	}

	for i := uint32(0); i < uint32(dacl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(dacl, i, &ace); err != nil {
			return false, nil, false, err
		}
		switch ace.Header.AceType {
		case windows.ACCESS_DENIED_ACE_TYPE:
			continue
		case windows.ACCESS_ALLOWED_ACE_TYPE:
		default:
			return false, nil, false, nil
		}
		// The SID is stored inline from SidStart; the ACE is owned by the DACL we hold.
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart)) //nolint:gosec // x/sys exposes no safe accessor for the inline SID
		entries = append(entries, allowEntry{sid: sid.String(), mask: ace.Mask})
	}

	return control&windows.SE_DACL_PROTECTED != 0, entries, true, nil
}

func trustedSIDs(tokenUser *windows.Tokenuser) map[string]bool {
	return map[string]bool{
		tokenUser.User.Sid.String(): true,
		systemSID:                   true,
		administratorsSID:           true,
	}
}

// isUserOnly applies the rule in WindowsPermissionManager.checkPermissionsIsUserOnly: the DACL
// must be protected, and its allow ACEs must be exactly the current user, SYSTEM and
// Administrators. Deny ACEs are ignored, as MATLAB ignores them. Callback and object ACEs are
// rejected, since MATLAB never writes them.
func isUserOnly(_ OSLayer, path string, _ bool) (bool, error) {
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false, err
	}

	protected, entries, ok, err := readAllowEntries(path)
	if err != nil {
		return false, err
	}
	return hasUserOnlyAccess(protected, entries, ok, trustedSIDs(tokenUser)), nil
}

func hasUserOnlyAccess(protected bool, entries []allowEntry, ok bool, trusted map[string]bool) bool {
	if !ok || !protected {
		return false
	}

	allowed := make(map[string]bool, len(entries))
	for _, e := range entries {
		allowed[e.sid] = true
	}
	if len(allowed) != len(trusted) {
		return false
	}
	for sid := range trusted {
		if !allowed[sid] {
			return false
		}
	}

	return true
}

// isOwnedByTrustedUser accepts an owner in the same trusted set as the DACL rule: the current
// user, SYSTEM and Administrators. Those principals already have full access under the DACL
// rule, so accepting them as owners adds no access.
func isOwnedByTrustedUser(_ OSLayer, path string) (bool, error) {
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false, err
	}

	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return false, err
	}

	return hasTrustedOwner(sd, trustedSIDs(tokenUser))
}

func hasTrustedOwner(sd *windows.SECURITY_DESCRIPTOR, trusted map[string]bool) (bool, error) {
	owner, _, err := sd.Owner()
	if err != nil {
		return false, err
	}
	if owner == nil {
		return false, nil
	}
	return trusted[owner.String()], nil
}

func isNotWritableByOthers(_ OSLayer, path string, _ bool) (bool, error) {
	tokenUser, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false, err
	}

	_, entries, ok, err := readAllowEntries(path)
	if err != nil {
		return false, err
	}
	return hasNoUntrustedWriteAccess(entries, ok, trustedSIDs(tokenUser)), nil
}

func hasNoUntrustedWriteAccess(entries []allowEntry, ok bool, trusted map[string]bool) bool {
	if !ok {
		return false
	}

	for _, e := range entries {
		if !trusted[e.sid] && e.mask&writeRights != 0 {
			return false
		}
	}

	return true
}
