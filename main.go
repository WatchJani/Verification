package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
)

type Node struct {
	next     *Node
	previous *Node
	key      string
}

type ModifiedDoubleLinkList struct {
	start        *Node
	expireLoader *Node
}

func (m *ModifiedDoubleLinkList) Add(key string, trigger time.Time) {
	node := &Node{
		next: m.start,
		key:  key,
	}

	if trigger.After(time.Now()) {
		m.expireLoader = node
	}

	if m.start != nil {
		m.start.previous = node
	}

	m.start = node
}

func (m *ModifiedDoubleLinkList) Regenerate(node *Node) {
	if node == m.start {
		return
	}

	if node.next != nil {
		node.next.previous = node.previous
	}

	if node.previous != nil {
		node.previous.next = node.next
		node.previous = nil
	}

	node.next = m.start
	m.start = node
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

type UserCode struct {
	code                string
	verificationCodeTry int
	time                time.Time //penal time
	generateCodeTry     int
	createdAt           time.Time
}

func (u *UserCode) CheckTimeExpire() (bool, time.Time) {
	return u.time.After(time.Now()), u.time
}

type VerificationCode struct {
	sync.Mutex
	Configuration
	user map[string]*UserCode
}

func NewCodeManager(configuration ...Configuration) VerificationCode {
	v := VerificationCode{
		user: make(map[string]*UserCode),
	}

	if len(configuration) > 0 {
		v.Configuration = configuration[0]
	}

	return v
}

func (v *VerificationCode) ValidateCode(key, code string) (bool, error) {
	v.Lock()
	defer v.Unlock()

	user, ok := v.user[key]
	if !ok {
		return false, errors.New("this user doesn't exist in our validation")
	}

	// time expire
	if ok, time := user.CheckTimeExpire(); !ok {
		return false, fmt.Errorf("this user doesnt has valid code anymore, code expire %v", time)
	}

	user.VerificationIncrease()

	if user.IsPenalTime() {
		return false, fmt.Errorf("you are currently in penalty time, %v", user.PenaltyDuration())
	}

	if user.CheckVerificationPenaltyTime(v.numberOfCodeVerification) {
		user.CreatePenaltyTime(time.Duration(v.penaltyTimeForCodeVerification))
		return false, fmt.Errorf("too many attempts, penalty applied for %v", user.PenaltyDuration())
	}

	validation := user.CheckValidation(code)
	delete(v.user, key)

	return validation, nil
}

func (v *VerificationCode) GenerateCode(key string) (string, error) {
	v.Lock()
	defer v.Unlock()

	user := v.user[key]
	if user == nil {
		user = &UserCode{}
		v.user[key] = user
	}

	user.GenerateIncrease()

	if user.IsPenalTime() {
		return "", fmt.Errorf("you are currently in penalty time, %v", user.PenaltyDuration())
	}

	if user.CheckGeneratePenaltyTime(v.numberOfCodeGenerate) {
		user.CreatePenaltyTime(time.Duration(v.penaltyTimeForCodeGenerate))
		return "", fmt.Errorf("too many attempts, penalty applied for %v", user.PenaltyDuration())
	}

	code, err := generateCode()
	if err != nil {
		return "", err
	}

	user.NewCode(code)
	user.SetGenerateTime(time.Duration(v.sessionDuration))
	user.ResetVerificationTry()

	return code, nil
}

type Configuration struct {
	numberOfCodeVerification       int
	penaltyTimeForCodeVerification int
	numberOfCodeGenerate           int
	penaltyTimeForCodeGenerate     int
	sessionDuration                int
}

func main() {
	configuration := Configuration{
		numberOfCodeVerification:       3,
		penaltyTimeForCodeGenerate:     15,
		numberOfCodeGenerate:           5,
		penaltyTimeForCodeVerification: 10,
		sessionDuration:                10,
	}

	codeManager := NewCodeManager(configuration)

	for range 150 {
		code, err := codeManager.GenerateCode("janko")
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Println(code)
	}
}
