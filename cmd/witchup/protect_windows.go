package main

import (
	"golang.org/x/sys/windows"
	"unsafe"
)

func protect(data []byte, open bool) ([]byte, error) {
	if len(data) == 0 || len(data) > 1<<20 {
		return nil, invalid
	}
	input := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var output windows.DataBlob
	var err error
	if open {
		err = windows.CryptUnprotectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	} else {
		err = windows.CryptProtectData(&input, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(output.Data)))
	view := unsafe.Slice(output.Data, output.Size)
	defer clear(view)
	return append([]byte(nil), view...), nil
}
