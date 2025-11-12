package controller8

import (
	"deifzar/katanam8/pkg/model8"

	"github.com/gin-gonic/gin"
	"github.com/projectdiscovery/katana/pkg/types"
)

type Controller8KatanamateInterface interface {
	InitCrawlerOptions([]model8.Endpoint8) (*types.CrawlerOptions, error)
	KatanamateScan(*gin.Context)
	KatanamateDomain(*gin.Context)
	KatanamateHostname(*gin.Context)
	KatanamateEndpoint(*gin.Context)
	HealthCheck(c *gin.Context)
	ReadinessCheck(c *gin.Context)
	RunKatanamate(bool, []model8.Endpoint8, *types.CrawlerOptions, uint64)
	handleNotificationErrorOnFullscan(fullscan bool, message string, urgency string)
	// RabbitMQBringConsumerBackAndPublishMessage() error
	// RabbitMQBringConsumerBack() error
	// RabbitMQPublishMessage() error
}
