package main

import (
	"git.mmeiblog.cn/mei/FatMonitor/internal"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	// r.LoadHTMLGlob("templates/*")

	r.POST("/receive/airConditioner", internal.HandleAirConditioner)

	r.GET("/public/:api", internal.HandleFrontendRequest)
	r.Static("/static", "./static")
	r.Run()
}
