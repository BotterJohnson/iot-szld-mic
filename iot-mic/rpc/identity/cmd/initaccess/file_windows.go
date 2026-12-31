package main

import (
	"golang.org/x/sys/windows"
	"os"
	"unsafe"
)

// privateDescriptor 禁用从父目录继承，仅给当前进程用户文件完全控制权。
func privateDescriptor() (*windows.SECURITY_DESCRIPTOR, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + user.User.Sid.String() + ")")
}

// createPrivateFile 自创建起即使用私有 ACL，避免先写入再收紧权限。
func createPrivateFile(path string) (*os.File, error) {
	descriptor, err := privateDescriptor()
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	attrs := windows.SecurityAttributes{SecurityDescriptor: descriptor}
	attrs.Length = uint32(unsafe.Sizeof(attrs))
	h, err := windows.CreateFile(name, windows.GENERIC_WRITE, 0, &attrs, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(h), path), nil
}

// isPrivate 复用前核对文件句柄上的实际 DACL，与创建时应有的私有权限一致。
func isPrivate(f *os.File) bool {
	want, err := privateDescriptor()
	if err != nil {
		return false
	}
	got, err := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	return err == nil && got.String() == want.String()
}
