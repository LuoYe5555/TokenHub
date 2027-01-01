//go:build !windows

// 非 Windows 平台：enc:v2 的钥匙存于各自系统的凭据库（macOS Keychain /
// Linux libsecret），暂未实现——返回 nil 后 decryptV2 解不出值，
// ReadLocal 对解密失败的字段有护栏（不会把密文灌进账号）。

package zcode

func readWindowsCredBlob() []byte { return nil }
