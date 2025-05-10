package controller8

import "deifzar/katanam8/pkg/model8"

type Controller8BurpmateInterface interface {
	GetSitemapByURLPrefix(string) (*model8.Sitemap8, error)
	SendSitemap(*model8.Sitemap8)
}
