package user_code

import (
	"root/modified_double_link_list"
	"time"
)

type UserCode struct {
	code                string
	verificationCodeTry int
	time                time.Time //penal time
	generateCodeTry     int
	ExpireTime          time.Time
	Node                *modified_double_link_list.Node
}

func (u UserCode) IsPenalTime() bool {
	return time.Now().Before(u.time)
}

func (u *UserCode) GenerateIncrease() {
	u.generateCodeTry++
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
	u.ExpireTime = time.Now().Add(time.Minute * duration)
}

func (u *UserCode) ResetVerificationTry() {
	u.verificationCodeTry = 0
}

func (u *UserCode) CheckTimeExpire() (bool, time.Time) {
	return time.Now().Before(u.ExpireTime), u.ExpireTime
}
