package internal

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

func HandleFrontendRequest(c *gin.Context) {
	api := c.Param("api")
	switch api {
	case "agent":
		handleListAgent(c)
	case "alarmStatus":
		handleAlarmStatus(c)
	default:
		c.JSON(404, gin.H{
			"code":    404,
			"message": "Not Found",
		})
	}
}

func handleListAgent(c *gin.Context) {
	db := HandleSqlConnection()
	defer db.Close()

	rows, err := db.Query("SELECT id, type, host, agentName FROM agents")
	if err != nil {
		log.Printf("查询数据库失败: %v\n", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据库查询失败"})
		return
	}
	defer rows.Close()

	var agents []struct {
		ID        int    `json:"id"`
		Type      string `json:"type"`
		Host      string `json:"host"`
		AgentName string `json:"agentName"`
	}

	for rows.Next() {
		var agent struct {
			ID        int    `json:"id"`
			Type      string `json:"type"`
			Host      string `json:"host"`
			AgentName string `json:"agentName"`
		}
		if err := rows.Scan(&agent.ID, &agent.Type, &agent.Host, &agent.AgentName); err != nil {
			log.Printf("扫描行失败: %v\n", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据解析失败"})
			return
		}
		agents = append(agents, agent)
	}

	if err := rows.Err(); err != nil {
		log.Printf("遍历结果失败: %v\n", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据遍历失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": agents})
}

func handleAlarmStatus(c *gin.Context) {
	db := HandleSqlConnection()
	defer db.Close()

	rows, err := db.Query("SELECT id, alarmType, expiration FROM alarmStatus")
	if err != nil {
		log.Printf("查询数据库失败: %v\n", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据库查询失败"})
		return
	}
	defer rows.Close()

	var alarms []struct {
		ID         int    `json:"id"`
		AlarmType  string `json:"alarmType"`
		Expiration int64  `json:"expiration"`
	}

	for rows.Next() {
		var alarm struct {
			ID         int    `json:"id"`
			AlarmType  string `json:"alarmType"`
			Expiration int64  `json:"expiration"`
		}
		if err := rows.Scan(&alarm.ID, &alarm.AlarmType, &alarm.Expiration); err != nil {
			log.Printf("扫描行失败: %v\n", err)
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据解析失败"})
			return
		}
		alarms = append(alarms, alarm)
	}

	if err := rows.Err(); err != nil {
		log.Printf("遍历结果失败: %v\n", err)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "数据遍历失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    200,
		"message": alarms,
	})
}
