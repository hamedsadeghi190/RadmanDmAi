package auth

import "testing"

func TestPasswordHashRoundTrip(t *testing.T) {
 encoded,err:=hashPassword("correct horse battery staple")
 if err!=nil {t.Fatal(err)}
 if !verifyPassword("correct horse battery staple",encoded) {t.Fatal("password did not verify")}
 if verifyPassword("wrong password",encoded) {t.Fatal("wrong password verified")}
}
