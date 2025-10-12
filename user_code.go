package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

type UserCode struct {
	code                string
	verificationCodeTry int
	time                time.Time //penal time
	generateCodeTry     int
	createdAt           time.Time
	node                *Node
}

func (u UserCode) IsPenalTime() bool {
	return time.Now().Before(u.time)
}

func (u *UserCode) GenerateIncrease() {
	u.generateCodeTry++
}

func generateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (u *UserCode) VerificationIncrease() {
	u.verificationCodeTry++
}

func (u *UserCode) CheckGeneratePenaltyTime(numberOfTry int) bool {
	return u.generateCodeTry > numberOfTry
}

func (u *UserCode) CheckVerificationPenaltyTime(numberOfTry int) bool {
	return u.verificationCodeTry > numberOfTry
}

func (u UserCode) CheckValidation(code string) bool {
	return u.code == code
}

func (u *UserCode) CreatePenaltyTime(penaltyTime time.Duration) {
	u.time = time.Now().Add(time.Minute * penaltyTime)
	u.verificationCodeTry = 0
	u.generateCodeTry = 0
}

func (u *UserCode) PenaltyDuration() time.Time {
	return u.time
}

func (u *UserCode) NewCode(code string) {
	u.code = code
}

func (u *UserCode) SetGenerateTime(duration time.Duration) {
	u.createdAt = time.Now().Add(time.Minute * duration)
}

func (u *UserCode) ResetVerificationTry() {
	u.verificationCodeTry = 0
}

func (u *UserCode) CheckTimeExpire() (bool, time.Time) {
	return u.time.After(time.Now()), u.time
}
