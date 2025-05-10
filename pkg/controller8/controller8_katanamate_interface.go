package controller8

import (
	"deifzar/katanam8/pkg/model8"
	"deifzar/katanam8/pkg/orchestrator8"

	"github.com/gin-gonic/gin"
	"github.com/projectdiscovery/katana/pkg/types"
)

type Controller8KatanamateInterface interface {
	InitCrawlerOptions([]model8.Endpoint8) (*types.CrawlerOptions, error)
	KatanamateScan(*gin.Context)
	KatanamateDomain(*gin.Context)
	KatanamateHostname(*gin.Context)
	KatanamateEndpoint(*gin.Context)
	RunKatanamate(bool, orchestrator8.Orchestrator8Interface, []model8.Endpoint8, *types.CrawlerOptions)
	// RabbitMQBringConsumerBackAndPublishMessage() error
	// RabbitMQBringConsumerBack() error
	// RabbitMQPublishMessage() error
}
