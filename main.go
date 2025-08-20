package main

import (
	"git.mmeiblog.cn/mei/FatMonitor/internal"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.LoadHTMLGlob("templates/*")
	r.GET("/", handleIndex)

	r.POST("/receive/airConditioner", internal.HandleAirConditioner)

	r.GET("/public/:api", internal.HandleFrontendRequest)
	r.Static("/static", "./static")
	r.Run(":6767")
	// TODO: 定时清理数据库
}

func handleIndex(c *gin.Context) {
	c.HTML(200, "index.html", gin.H{})
}
