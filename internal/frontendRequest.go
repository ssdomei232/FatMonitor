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
	case "airConditioner1Preview":
		agentID, err := strconv.Atoi(c.Param("id"))
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code":    400,
				"message": "无效的参数",
			})
			return
		}
		handleAirConditionerPreview(c, agentID)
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
func handleAirConditionerPreview(c *gin.Context, agentID int) {
	// db := HandleSqlConnection()
	// defer db.Close()

	// rows, err := db.Query("SELECT id, type, host, agentName FROM agents")
	// if err != nil {
	// 	log.Printf("数据库查询失败: %v\n", err)
	// 	c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "数据库查询失败", "message": err})
	// 	return
	// }
	// defer rows.Close()

	// var agents []struct {
	// 	ID        int    `json:"id"`
	// 	AgentName string `json:"agentName"`
	// }

	// for rows.Next() {
	// 	var agent struct {
	// 		ID        int    `json:"id"`
	// 		AgentName string `json:"agentName"`
	// 	}
	// 	if err := rows.Scan(&agent.ID, &agent.Type, &agent.Host, &agent.AgentName); err != nil {
	// 		log.Printf("扫描行失败: %v\n", err)
	// 		c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "扫描行失败", "message": err})
	// 		return
	// 	}
	// 	agents = append(agents, agent)
	// }

	// if err := rows.Err(); err != nil {
	// 	log.Printf("数据遍历失败: %v\n", err)
	// 	c.AbortWithStatusJSON(500, gin.H{"code": 500, "error": "数据遍历失败", "message": err})
	// 	return
	// }

	// c.JSON(http.StatusOK, gin.H{
	// 	"code":    200,
	// 	"message": agents})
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
