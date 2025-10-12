package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"root/modified_double_link_list"
	"root/user_code"
	"sync"
	"time"
)

func generateCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%06d", n.Int64()), nil
}

type VerificationCode struct {
	sync.Mutex
	Configuration
	user map[string]*user_code.UserCode
	modified_double_link_list.ModifiedDoubleLinkList
	ticker *time.Ticker
}

func (v *VerificationCode) Delete() {
	for {
		expireKey, isExpired := v.ExpiredTime()
		if !isExpired {
			break
		}

		delete(v.user, expireKey)
	}
}

func NewCodeManager(configuration ...Configuration) *VerificationCode {
	v := VerificationCode{
		user:   make(map[string]*user_code.UserCode),
		ticker: time.NewTicker(10 * time.Minute),
	}

	if len(configuration) > 0 {
		v.Configuration = configuration[0]
	}

	go func() {
		for {
			<-v.ticker.C
			v.Delete()
		}
	}()

	return &v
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
		v.ModifiedDoubleLinkList.Delete(user.Node)
		delete(v.user, key)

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

	if !validation {
		return false, errors.New("wrong number for validation")
	}

	v.ModifiedDoubleLinkList.Delete(user.Node)
	delete(v.user, key)

	return validation, nil
}

func (v *VerificationCode) GenerateCode(key string) (string, error) {
	v.Lock()
	defer v.Unlock()

	user := v.user[key]
	if user == nil {
		time := time.Now().Add(time.Duration(v.sessionDuration) * time.Minute)
		currentNode := v.Add(key, time)
		// v.CheckPoint(currentNode)

		user = &user_code.UserCode{
			Node:       currentNode,
			ExpireTime: time,
		}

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
	// user.ResetVerificationTry()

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

	code, err := codeManager.GenerateCode("janko")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(code)

	for range 345 {
		fmt.Println(codeManager.ValidateCode("janko", "4554"))
	}

}
