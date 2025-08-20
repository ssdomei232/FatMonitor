package internal

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"git.mmeiblog.cn/mei/FatMonitor/configs"
	_ "github.com/mattn/go-sqlite3"
)

const expirationDuration = 20 * 60

func HandleAlarm(agentID int, alarmType string, timestamp int64) {
	alarmName, err := getAlarmName(agentID, alarmType)
	if err != nil {
		log.Printf("数据库查询失败: %v, alarmType=%s\n", err, alarmType)
		return
	}
	agentName, err := getAgentName(agentID)
	if err != nil {
		log.Printf("数据库查询失败: %v, alarmType=%s\n", err, alarmType)
		return
	}
	message := fmt.Sprintf("[告警]: %s%s", agentName, alarmName)
	db := HandleSqlConnection()
	if db == nil {
		log.Printf("数据库连接失败: alarmType=%s\n", alarmType)
		return
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		log.Printf("启动事务失败: %v, alarmType=%s\n", err, alarmType)
		return
	}

	var expirationTime int64
	err = tx.QueryRow("SELECT expirationTime FROM alarmStatus WHERE agentID = ? AND alarmType = ?", agentID, alarmType).
		Scan(&expirationTime)

	if err != nil {
		log.Printf("查询报警状态失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}

	if timestamp > expirationTime {
		_, err := tx.Exec("UPDATE alarmStatus SET expirationTime = ? WHERE alarmType = ?",
			timestamp+expirationDuration, alarmType)
		if err != nil {
			log.Printf("更新过期时间失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}
		log.Printf("更新过期时间成功")
		sendDingTalkNotification(message)
	}

	err = tx.Commit()
	if err != nil {
		log.Printf("提交事务失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}
}

func HandleNormal(agentID int, alarmType string, timestamp int64) {
	db := HandleSqlConnection()
	if db == nil {
		log.Printf("数据库连接失败: alarmType=%s\n", alarmType)
		return
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		log.Printf("启动事务失败: %v, alarmType=%s\n", err, alarmType)
		return
	}

	var expirationTime int64
	err = tx.QueryRow("SELECT expirationTime FROM alarmStatus WHERE agentID = ? AND alarmType = ?", agentID, alarmType).
		Scan(&expirationTime)

	if err != nil {
		log.Printf("查询报警状态失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}

	if timestamp < expirationTime {
		_, err := tx.Exec("UPDATE alarmStatus SET expirationTime = ? WHERE alarmType = ?",
			timestamp-1, alarmType)
		if err != nil {
			log.Printf("更新过期时间失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}
		alarmName, err := getAlarmName(agentID, alarmType)
		if err != nil {
			log.Printf("数据库查询失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}
		agentName, err := getAgentName(agentID)
		if err != nil {
			log.Printf("数据库查询失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}
		message := fmt.Sprintf("[恢复]: %s%s ", agentName, alarmName)
		sendDingTalkNotification(message)
	}

	err = tx.Commit()
	if err != nil {
		log.Printf("提交事务失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}
}

func getAlarmName(agentID int, alarmType string) (alarmName string, err error) {
	db := HandleSqlConnection()
	if db == nil {
		return "", errors.New("数据库打开失败")
	}
	defer db.Close()

	err = db.QueryRow("SELECT alarmName FROM alarmStatus WHERE agentID = ? AND alarmType = ?", agentID, alarmType).Scan(&alarmName)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		log.Printf("数据库查询失败: %v", err)
		return "", err
	}
	return alarmName, nil
}

func sendDingTalkNotification(message string) error {
	msg := map[string]any{
		"msgtype": "text",
		"text":    map[string]string{"content": message},
	}
	jsonBytes, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", configs.DingTalkURL, strings.NewReader(string(jsonBytes)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("钉钉API请求失败，状态码: %d", resp.StatusCode)
	}
	return nil
}
