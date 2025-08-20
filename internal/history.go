package internal

import "log"

func RecordACHistory(agentID int, timestamp int64, data uint64, dataType string) {
	db := HandleSqlConnection()
	defer db.Close()
	if db == nil {
		log.Printf("数据库连接失败: agentID=%d, timestamp=%d, data=%d, dataType=%s\n", agentID, timestamp, data, dataType)
		return
	}

	db.Exec("INSERT INTO acHistory (agentID, timestamp, data, dataType) VALUES (?, ?, ?, ?)", agentID, timestamp, data, dataType)
}
