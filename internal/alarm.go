package internal

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"git.mmeiblog.cn/mei/FatMonitor/configs"
	_ "github.com/mattn/go-sqlite3"
)

const expirationDuration = 20 * 60

func HandleAlarm(alarmType string, timestamp int64) {
	message := fmt.Sprintf("[告警]: %s", alarmType)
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
	err = tx.QueryRow("SELECT expirationTime FROM alarmStatus WHERE alarmType = ? FOR UPDATE", alarmType).
		Scan(&expirationTime)

	switch {
	case err == sql.ErrNoRows:
		// 插入新记录
		_, err := tx.Exec("INSERT INTO alarmStatus (alarmType, expirationTime) VALUES (?, ?)",
			alarmType, timestamp+expirationDuration)
		if err != nil {
			log.Printf("插入新记录失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}
		log.Printf("插入新记录成功")

		// 新插入的记录直接触发通知
		sendDingTalkNotification(message)

	case err != nil:
		log.Printf("查询报警状态失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return

	default:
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
	}

	err = tx.Commit()
	if err != nil {
		log.Printf("提交事务失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}
}

func HandleNormal(alarmType string, timestamp int64) {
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
	err = tx.QueryRow("SELECT expirationTime FROM alarmStatus WHERE alarmType = ? FOR UPDATE", alarmType).
		Scan(&expirationTime)

	switch {
	case err == sql.ErrNoRows:
		// 插入新记录
		_, err := tx.Exec("INSERT INTO alarmStatus (type, expirationTime) VALUES (?, ?)",
			alarmType, timestamp-1)
		if err != nil {
			log.Printf("插入新记录失败: %v, alarmType=%s\n", err, alarmType)
			tx.Rollback()
			return
		}

	case err != nil:
		log.Printf("查询报警状态失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return

	default:
		if timestamp < expirationTime {
			_, err := tx.Exec("UPDATE alarmStatus SET expirationTime = ? WHERE alarmType = ?",
				timestamp-1, alarmType)
			if err != nil {
				log.Printf("更新过期时间失败: %v, alarmType=%s\n", err, alarmType)
				tx.Rollback()
				return
			}
			message := fmt.Sprintf("[恢复]: %s ", alarmType)
			sendDingTalkNotification(message)
		}
	}

	err = tx.Commit()
	if err != nil {
		log.Printf("提交事务失败: %v, alarmType=%s\n", err, alarmType)
		tx.Rollback()
		return
	}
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
