package util

import "testing"

func TestPasswordHashing(t *testing.T) {
	password := "my-secret-password-123"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}

	if hash == password {
		t.Error("Hashed password should not be the same as the original password")
	}

	t.Run("correct password", func(t *testing.T) {
		if !CheckPasswordHash(password, hash) {
			t.Error("CheckPasswordHash() should return true for correct password")
		}
	})

	t.Run("incorrect password", func(t *testing.T) {
		if CheckPasswordHash("wrong-password", hash) {
			t.Error("CheckPasswordHash() should return false for incorrect password")
		}
	})
}
```
