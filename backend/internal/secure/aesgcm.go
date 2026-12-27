package secure

import (
 "crypto/aes"
 "crypto/cipher"
 "crypto/rand"
 "encoding/base64"
 "errors"
 "io"
)

func DecodeAESKey(encoded string)([]byte,error){ key,err:=base64.StdEncoding.DecodeString(encoded);if err!=nil{return nil,err};if len(key)!=32{return nil,errors.New("AES-256 key must be 32 bytes")};return key,nil }
func Encrypt(key,plaintext []byte)([]byte,error){block,err:=aes.NewCipher(key);if err!=nil{return nil,err};gcm,err:=cipher.NewGCM(block);if err!=nil{return nil,err};nonce:=make([]byte,gcm.NonceSize());if _,err=io.ReadFull(rand.Reader,nonce);err!=nil{return nil,err};return append(nonce,gcm.Seal(nil,nonce,plaintext,nil)...),nil}
func Decrypt(key,ciphertext []byte)([]byte,error){block,err:=aes.NewCipher(key);if err!=nil{return nil,err};gcm,err:=cipher.NewGCM(block);if err!=nil{return nil,err};if len(ciphertext)<gcm.NonceSize(){return nil,errors.New("ciphertext is too short")};nonce:=ciphertext[:gcm.NonceSize()];return gcm.Open(nil,nonce,ciphertext[gcm.NonceSize():],nil)}
