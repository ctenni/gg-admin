package encryptTool

import (
	"crypto/sha256"
	"encoding/hex"
)

/*
使用 SHA256 哈希
*/
func SHA256HashSum256String(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
