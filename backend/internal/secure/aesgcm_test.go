package secure

import (
 "bytes"
 "testing"
)

func TestAESGCMRoundTripAndTamper(t *testing.T){
 key:=bytes.Repeat([]byte{7},32);plain:=[]byte("instagram-access-token")
 encrypted,err:=Encrypt(key,plain);if err!=nil{t.Fatal(err)}
 decrypted,err:=Decrypt(key,encrypted);if err!=nil{t.Fatal(err)}
 if !bytes.Equal(plain,decrypted){t.Fatal("decrypted value differs")}
 encrypted[len(encrypted)-1]^=1
 if _,err:=Decrypt(key,encrypted);err==nil{t.Fatal("tampered ciphertext was accepted")}
}
