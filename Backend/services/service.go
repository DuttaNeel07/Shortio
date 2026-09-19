package services


import(
	"crypto/sha256"
	"encoding/hex"
)

func CreateHash(url string) string{
	hasher := sha256.New()
	hasher.Write([]byte(url))
	short := hex.EncodeToString(hasher.Sum(nil))
	return (short[5 : 12])
}