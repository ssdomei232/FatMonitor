package internal

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func HandleFrontendRequest(c *gin.Context) {
	api := c.Param("api")
	switch api {
	case "acPreview":
		handleACPreview(c)
	case "acHistory":
		GetACHistory(c)
	case "warning": // 负责最上方告警框(没有告警就显示一切正常)
		handleWaring(c)
	default:
		c.JSON(404, gin.H{
			"code":    404,
			"message": "Not Found",
		})
	}
}

// 查询空调概况
func handleACPreview(c *gin.Context) {
	agentID, err := strconv.Atoi(c.DefaultQuery("id", ""))
	if err != nil {
		c.JSON(400, gin.H{
			"code":    400,
			"message": "无效的参数",
		})
		return
	}
	db := HandleSqlConnection()
	defer db.Close()

	type ACPreview struct {
		Timestamp      int64 `json:"timestamp"`
		SupplyTemp     uint16
		IndoorTemp     uint16
		IndoorHumidity uint16
		Comp1          bool
		Comp2          bool
	}

	queryList := []string{"SupplyTemp", "IndoorTemp", "IndoorHumidity", "Comp1", "Comp2"}
	var previewMessage ACPreview
	for _, dataType := range queryList {
		var data uint64
		err := db.QueryRow("SELECT data FROM ACHistory WHERE agentID = ? AND dataType = ? ORDER BY timestamp DESC LIMIT 1", agentID, dataType).Scan(&data)
		if err != nil {
			c.JSON(400, gin.H{
				"code":    400,
				"message": "无效的参数",
			})
			return
		}

		switch dataType {
		case "SupplyTemp":
			previewMessage.SupplyTemp = uint16(data)
		case "IndoorTemp":
			previewMessage.IndoorTemp = uint16(data)
		case "IndoorHumidity":
			previewMessage.IndoorHumidity = uint16(data)
		case "Comp1":
			previewMessage.Comp1 = data != 0
		case "Comp2":
			previewMessage.Comp2 = data != 0
		}
	}
	err = db.QueryRow("SELECT timestamp FROM acHistory WHERE agentID = ? ORDER BY timestamp DESC LIMIT 1", agentID).Scan(&previewMessage.Timestamp)
	if err != nil {
		c.JSON(200, gin.H{
			"code":    500,
			"message": "Failed to query latest timestamp",
		})
		return
	}

	c.JSON(200, gin.H{
		"code":    200,
		"message": previewMessage,
	})
}

// 查询正在告警的项目
func handleWaring(c *gin.Context) {
	var agentID int
	now := time.Now().Unix()
	db := HandleSqlConnection()
	defer db.Close()

	rows, err := db.Query("SELECT agentID, alarmType, expirationTime, alarmName FROM alarmStatus") // expirationTime-20m 设为最近一次告警时间
	if err != nil {
		log.Printf("数据库查询失败: %v\n", err)
		c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "数据库查询失败", "message": err})
		return
	}
	defer rows.Close()

	var warnings []struct {
		AgentName  string `json:"agentName"`
		AlarmType  string `json:"alarmType"`
		Expiration int64  `json:"startAt"`
		AlarmName  string `json:"alarmName"`
	}

	for rows.Next() {
		var warning struct {
			AgentName  string `json:"agentName"`
			AlarmType  string `json:"alarmType"`
			Expiration int64  `json:"startAt"`
			AlarmName  string `json:"alarmName"`
		}
		if err := rows.Scan(&agentID, &warning.AlarmType, &warning.Expiration, &warning.AlarmName); err != nil {
			log.Printf("扫描行失败: %v\n", err)
			c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "扫描行失败", "message": err})
			return
		}
		if warning.Expiration > now {
			warning.Expiration -= 20 * 60
			warning.AgentName, err = getAgentName(agentID)
			if err != nil {
				log.Printf("获取设备名称失败: %v\n", err)
				c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "获取设备名称失败", "message": err})
				return
			}
			warnings = append(warnings, warning)
		}
	}

	if err := rows.Err(); err != nil {
		log.Printf("数据遍历失败: %v\n", err)
		c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "数据遍历失败", "message": err})
		return
	}

	var hasWarnings bool
	if len(warnings) == 0 {
		hasWarnings = false
	} else {
		hasWarnings = true
	}

	c.JSON(http.StatusOK, gin.H{
		"code":        200,
		"hasWarnings": hasWarnings,
		"message":     warnings,
	})
}

// 查询指定空调的历史数据
func GetACHistory(c *gin.Context) {
	dataTpye := c.DefaultQuery("type", "")
	agentID, err := strconv.Atoi(c.DefaultQuery("id", ""))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": "无效的参数",
		})
		return
	}

	type ACHistory struct {
		AgentID   int    `json:"agentID"`
		Timestamp int64  `json:"timestamp"`
		Data      uint64 `json:"data"`
	}
	var history []ACHistory
	db := HandleSqlConnection()
	if db == nil {
		log.Printf("数据库打开失败")
		c.AbortWithStatusJSON(500, gin.H{"code": 500, "message": "数据库打开失败"})
		return
	}
	defer db.Close()
	rows, err := db.Query("SELECT agentID, timestamp, data FROM ACHistory WHERE agentID = ? AND dataType = ? ORDER BY timestamp DESC LIMIT 100", agentID, dataTpye)
	if err != nil {
		log.Printf("数据库查询失败: %v\n", err)
		c.AbortWithStatusJSON(500, gin.H{"code": 500, "message": "数据库查询失败"})
		return
	}
	defer rows.Close()
	for rows.Next() {
		var historyItem ACHistory
		rows.Scan(&historyItem.AgentID, &historyItem.Timestamp, &historyItem.Data)
		history = append(history, historyItem)
	}
	c.JSON(200, gin.H{"code": 200, "message": history})
}

func getAgentName(agentID int) (agentName string, err error) {
	db := HandleSqlConnection()
	if db == nil {
		return "", errors.New("数据库打开失败")
	}
	defer db.Close()

	err = db.QueryRow("SELECT agentName FROM agents WHERE id = ?", agentID).Scan(&agentName)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		log.Printf("数据库查询失败: %v", err)
		return "", err
	}
	return agentName, nil
}
