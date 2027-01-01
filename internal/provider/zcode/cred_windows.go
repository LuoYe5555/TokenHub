//go:build windows

// enc:v2 钥匙来源（Windows 专属）：凭据管理器里「<sha256hex>.ZCode Credential
// Encryption」条目，blob 为 UTF-16LE 的 43 字符 base64url 串，解码即 32 字节密钥。

package zcode

import (
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

// readWindowsCredBlob 枚举 Windows 凭据管理器，找 ".ZCode Credential Encryption"
// 条目，取 blob（UTF-16LE 字符串）做 base64url 解码。
func readWindowsCredBlob() []byte {
	advapi32 := syscall.NewLazyDLL("advapi32.dll")
	enum := advapi32.NewProc("CredEnumerateW")
	free := advapi32.NewProc("CredFree")
	var count uint32
	var list unsafe.Pointer
	ret, _, _ := enum.Call(0, 0,
		uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&list)))
	if ret == 0 || count == 0 {
		return nil
	}
	defer free.Call(uintptr(list))
	type credential struct {
		Flags, Type         uint32
		TargetName, Comment *uint16
		LastWritten         [2]uint32
		BlobSize            uint32
		Blob                *byte
		Persist, AttrCount  uint32
		Attributes          uintptr
		TargetAlias, User   *uint16
	}
	const suffix = ".ZCode Credential Encryption"
	entries := unsafe.Slice((**credential)(list), count)
	for _, c := range entries {
		if c == nil || c.TargetName == nil || c.Blob == nil || c.BlobSize == 0 {
			continue
		}
		if !strings.HasSuffix(utf16ToString(c.TargetName), suffix) {
			continue
		}
		blob := unsafe.Slice((*byte)(c.Blob), c.BlobSize)
		// blob 是 UTF-16LE 编码的 base64url 字符串
		u := make([]uint16, 0, c.BlobSize/2)
		for i := 0; i+1 < len(blob); i += 2 {
			u = append(u, uint16(blob[i])|uint16(blob[i+1])<<8)
		}
		s := strings.TrimSpace(string(utf16.Decode(u)))
		if key := b64urlDecode(s); len(key) == 32 {
			return key
		}
	}
	return nil
}

func utf16ToString(p *uint16) string {
	if p == nil {
		return ""
	}
	var out []uint16
	for i := 0; ; i++ {
		c := *(*uint16)(unsafe.Add(unsafe.Pointer(p), i*2))
		if c == 0 {
			break
		}
		out = append(out, c)
	}
	return string(utf16.Decode(out))
}
