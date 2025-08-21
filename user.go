package main

// import (
// 	"io/ioutil"
// 	"os"
// 	"strconv"
// 	"strings"
// )

// func saveUserID(userID int64) error {
// 	f, err := os.OpenFile("users.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
// 	if err != nil {
// 		return err
// 	}
// 	defer f.Close()
// 	_, err = f.WriteString(strconv.FormatInt(userID, 10) + "\n")
// 	return err
// }

// func getUserIDs() ([]string, error) {
// 	data, err := ioutil.ReadFile("test/users.txt")
// 	if err != nil {
// 		return nil, err
// 	}
// 	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
// 	var userIDs []string
// 	for _, line := range lines {
// 		if line != "" {
// 			userIDs = append(userIDs, line)
// 		}
// 	}
// 	return userIDs, nil
// }
