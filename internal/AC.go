package internal

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
)

type airConditionerBodyMessage struct {
	AgentID   int      `json:"agentID"`
	Timestamp int64    `json:"timestamp"`
	Message   ACStatus `json:"message"`
}

type ACStatus struct {
	// 开关量 (BOOL)
	FanProtect        bool `json:"fanProtect"`        // 送风机保护
	FanPressureSwitch bool `json:"fanPressureSwitch"` // 送风压差开关
	PhaseProtect      bool `json:"phaseProtect"`      // 相许保护
	FireLinkage       bool `json:"fireLinkage"`       // 防火连锁开关
	HeaterOverheat    bool `json:"heaterOverheat"`    // 电加热过热
	RemoteSwitch      bool `json:"remoteSwitch"`      // 远程开关
	HumidifierFault   bool `json:"humidifierFault"`   // 加湿器故障
	Comp1HighPressure bool `json:"comp1HighPressure"` // 1#压机高压
	Comp1LowPressure  bool `json:"comp1LowPressure"`  // 1#压机低压
	Comp1Overload     bool `json:"comp1Overload"`     // 1#压机过载
	Cond1Overload     bool `json:"cond1Overload"`     // 1#冷凝风机过载
	Comp2HighPressure bool `json:"comp2HighPressure"` // 2#压机高压
	Comp2LowPressure  bool `json:"comp2LowPressure"`  // 2#压机低压
	Comp2Overload     bool `json:"comp2Overload"`     // 2#压机过载
	Cond2Overload     bool `json:"cond2Overload"`     // 2#冷凝风机过载
	RunSignal         bool `json:"runSignal"`         // 运行信号
	FaultSignal       bool `json:"faultSignal"`       // 故障信号
	Valve             bool `json:"valve"`             // 风阀
	SupplyFan         bool `json:"supplyFan"`         // 送风机
	Comp1             bool `json:"comp1"`             // 1#压机
	Cond1             bool `json:"cond1"`             // 1#冷凝风机
	Comp2             bool `json:"comp2"`             // 2#压机
	Cond2             bool `json:"cond2"`             // 2#冷凝风机
	Heater1           bool `json:"heater1"`           // 1#电加热
	Heater2           bool `json:"heater2"`           // 2#电加热

	// 模拟量 (WORD)
	SupplyTemp     uint16 // 送风温度
	IndoorTemp     uint16 // 室内温度
	IndoorHumidity uint16 // 室内湿度
}

// analogThresholds 存储每个模拟量字段的阈值范围
var analogThresholds = map[string][2]uint16{
	"SupplyTemp":     {0, 100}, // 送风温度范围 0~100
	"IndoorTemp":     {0, 50},  // 室内温度范围 0~50
	"IndoorHumidity": {0, 100}, // 室内湿度范围 0~100
}

// 获取模拟量字段的阈值范围
func getAnalogThreshold(fieldName string) (low, high uint16) {
	threshold, ok := analogThresholds[fieldName]
	if !ok {
		return 0, 100 // 默认范围
	}
	return threshold[0], threshold[1]
}

func HandleAirConditioner(c *gin.Context) {
	var receivedData airConditionerBodyMessage

	if err := c.ShouldBindJSON(&receivedData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code":    400,
			"message": err,
		})
		return
	}

	// 使用反射遍历 ACStatus 结构体字段
	ac := receivedData.Message
	val := reflect.ValueOf(ac)
	typ := reflect.TypeOf(ac)

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i)

		switch field.Type.Kind() {
		case reflect.Bool:
			if field.Name == "RemoteSwitch" || field.Name == "RunSignal" || field.Name == "Cond1" || field.Name == "Cond2" { // Need skip projects
				continue
			} else if field.Name == "Comp1" || field.Name == "Comp2" {
				RecordACHistory(receivedData.AgentID, receivedData.Timestamp, func(b bool) uint64 {
					if b {
						return 1
					}
					return 0
				}(value.Bool()), field.Name)
			} else if value.Bool() {
				HandleAlarm(receivedData.AgentID, field.Name, receivedData.Timestamp)
			} else if !value.Bool() {
				HandleNormal(receivedData.AgentID, field.Name, receivedData.Timestamp)
			}
		case reflect.Uint16:
			low, high := getAnalogThreshold(field.Name)
			v := value.Uint()
			RecordACHistory(receivedData.AgentID, receivedData.Timestamp, v, field.Name) // Recored History Data
			if v < uint64(low) {
				alarmType := fmt.Sprintf("%s%s", field.Name, "Low")
				HandleAlarm(receivedData.AgentID, alarmType, receivedData.Timestamp)
			} else if v > uint64(high) {
				alarmType := fmt.Sprintf("%s%s", field.Name, "High")
				HandleAlarm(receivedData.AgentID, alarmType, receivedData.Timestamp)
			}
		}
	}

	c.JSON(200, gin.H{
		"code":    200,
		"message": "success",
	})
}

// 此函数用于开发时批量插入数据(用apifox请求一下就行)
// func HandleAirConditioner(c *gin.Context) {
// 	var receivedData airConditionerBodyMessage

// 	if err := c.ShouldBindJSON(&receivedData); err != nil {
// 		c.JSON(http.StatusBadRequest, gin.H{
// 			"code":    400,
// 			"message": err,
// 		})
// 		return
// 	}

// 	// 使用反射遍历 ACStatus 结构体字段
// 	ac := receivedData.Message
// 	typ := reflect.TypeOf(ac)

// 	for i := 0; i < typ.NumField(); i++ {
// 		field := typ.Field(i)

// 		switch field.Type.Kind() {
// 		case reflect.Bool:
// 			db := HandleSqlConnection()
// 			alarmName, _ := getAlarmName(1, field.Name)
// 			db.Exec("INSERT INTO alarmStatus (agentID, expirationTime, alarmName, alarmType) VALUES (?, ?, ?, ?)", 2, time.Now().Unix(), alarmName, field.Name)
// 			log.Printf("Inserted alarm into database: %s", field.Name)
// 		case reflect.Uint16:
// 			continue
// 		}
// 	}
// }
