package app

import (
	"path/filepath"
	"runtime"
	"strings"
	"unsafe"

	"github.com/deploymenttheory/go-bindings-win32/bindings/runtime/win32"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/foundation"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/system/com"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/system/systemservices"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/system/variant"
	"github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/shell"
	shellcommon "github.com/deploymenttheory/go-bindings-win32/bindings/win32/ui/shell/common"
	"golang.org/x/sys/windows"
)

var shellFileName = foundation.PROPERTYKEY{
	Fmtid: win32.GUID{Data1: 0x41cf5ae0, Data2: 0xf75a, Data3: 0x4806, Data4: [8]byte{0xbd, 0x87, 0x59, 0xc7, 0xd9, 0x24, 0x8e, 0xb9}},
	Pid:   100,
}

func revealFontFile(path string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	status, err := com.CoInitializeEx(uint32(com.COINIT_APARTMENTTHREADED))
	if err == nil {
		defer com.CoUninitialize()
	} else if uint32(status) != uint32(windows.RPC_E_CHANGED_MODE) {
		return err
	}

	systemFonts, err := windows.KnownFolderPath(windows.FOLDERID_Fonts, 0)
	if err != nil {
		return err
	}
	var item *shellcommon.ITEMIDLIST
	if strings.EqualFold(filepath.Dir(path), systemFonts) {
		item, err = findSystemFontItem(systemFonts, filepath.Base(path))
	} else {
		err = shell.SHParseDisplayName(path, nil, &item, 0, nil)
	}
	if err != nil {
		return err
	}
	defer shell.ILFree(item)
	return shell.SHOpenFolderAndSelectItems(item, nil, 0)
}

func findSystemFontItem(path, name string) (*shellcommon.ITEMIDLIST, error) {
	var folderID *shellcommon.ITEMIDLIST
	if err := shell.SHParseDisplayName(path, nil, &folderID, 0, nil); err != nil {
		return nil, err
	}
	defer shell.ILFree(folderID)

	var desktop *shell.IShellFolder
	if err := shell.SHGetDesktopFolder(&desktop); err != nil {
		return nil, err
	}
	defer desktop.Release()

	item, err := findFontInShellFolder(desktop, folderID, name)
	if err == nil && item == nil {
		err = windows.ERROR_FILE_NOT_FOUND
	}
	return item, err
}

func findFontInShellFolder(parent *shell.IShellFolder, folderID *shellcommon.ITEMIDLIST, name string) (*shellcommon.ITEMIDLIST, error) {
	var unknown *win32.IUnknown
	if err := parent.BindToObject(folderID, nil, &shell.IID_IShellFolder2, &unknown); err != nil {
		return nil, err
	}
	defer unknown.Release()
	folder := win32.Cast[shell.IShellFolder2](unknown)

	var entries *shell.IEnumIDList
	flags := shell.SHCONTF_FOLDERS | shell.SHCONTF_NONFOLDERS | shell.SHCONTF_INCLUDEHIDDEN
	if err := folder.EnumObjects(0, uint32(flags), &entries); err != nil || entries == nil {
		return nil, err
	}
	defer entries.Release()

	child := make([]*shellcommon.ITEMIDLIST, 1)
	for {
		status, err := entries.Next(child, nil)
		if err != nil || status == win32.S_FALSE {
			return nil, err
		}
		item := child[0]
		attributes := uint32(systemservices.SFGAO_FOLDER)
		var match *shellcommon.ITEMIDLIST
		if folder.GetAttributesOf(child, &attributes) == nil && attributes != 0 {
			match, err = findFontInShellFolder(&folder.IShellFolder, item, name)
		} else if strings.EqualFold(shellItemFileName(folder, item), name) {
			match = shell.ILCombine(nil, item)
		}
		shell.ILFree(item)
		if match != nil {
			defer shell.ILFree(match)
			combined := shell.ILCombine(folderID, match)
			if combined == nil {
				return nil, win32.E_OUTOFMEMORY
			}
			return combined, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

func shellItemFileName(folder *shell.IShellFolder2, item *shellcommon.ITEMIDLIST) string {
	var value variant.VARIANT
	if err := folder.GetDetailsEx(item, &shellFileName, &value); err != nil {
		return ""
	}
	defer variant.VariantClear(&value)
	var text foundation.PWSTR
	if err := variant.VariantToStringAlloc(&value, &text); err != nil {
		return ""
	}
	defer com.CoTaskMemFree(unsafe.Pointer(text))
	return windows.UTF16PtrToString(text)
}
