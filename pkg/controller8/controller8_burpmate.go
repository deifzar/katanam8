package controller8

import (
	"bufio"
	"crypto/tls"
	"deifzar/katanam8/pkg/log8"
	"deifzar/katanam8/pkg/model8"
	"deifzar/katanam8/pkg/utils"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/itchyny/gojq"
)

type Controller8Burpmate struct {
	BurpAPILocation   string
	BurpProxyLocation string
}

func NewController8Burpmate(bAPI string, bProxy string) Controller8BurpmateInterface {
	return &Controller8Burpmate{
		BurpAPILocation:   bAPI,
		BurpProxyLocation: bProxy,
	}
}

func (m *Controller8Burpmate) GetSitemapByURLPrefix(urlPrefix string) (*model8.Sitemap8, error) {
	var s8 *model8.Sitemap8

	_, err := url.Parse(m.BurpAPILocation)
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("error parsing the URL where Burpmate is located.")
		return s8, err
	}

	var myClient = &http.Client{Timeout: 10 * time.Second}

	response, err := myClient.Get(m.BurpAPILocation + "/burp/target/sitemap?urlPrefix=" + urlPrefix)
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msgf("get request to Burp return error when trying to extract sitemap for %s.", urlPrefix)
		return s8, err
	}
	defer response.Body.Close()

	// query, err := gojq.Parse(". | group_by(.host) | map({host: first.host,per_host:(group_by(.port) | map({port: first.port, per_port:(group_by(.info.severity) | map({severity: first.info.severity, per_severity:(group_by(.template)|map({template: first.template,type:first.type,info:first.info.name, description:first.info.description, found:first.\"matched-at\"}))}))}))})")
	query, err := gojq.Parse("if (.messages[0].port == 443) then .messages | map(select((.statusCode >= 200 and .statusCode < 300) or .statusCode == 405 or .statusCode == 415) | {endpoint:.url | sub(\"(?<x>^[^/]+[^:]+):\\\\443(?<y>.*)\"; \"\\(.x)\\(.y)\"; \"\"), method:.method, parameters: [.parameters[] | select(.type == \"PARAM_URL\" or .type == \"PARAM_BODY\") | .name] | sort}) | {sitemap:.} else .messages | map(select((.statusCode >= 200 and .statusCode < 300) or .statusCode == 405 or .statusCode == 415) | {endpoint:.url, method:.method, parameters: [.parameters[] | select(.type == \"PARAM_URL\" or .type == \"PARAM_BODY\") | .name] | sort}) | {sitemap:.} end")
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("something wrong with the 'jq' filter.")
		return s8, err
	}

	var respJSON any
	err = json.NewDecoder(response.Body).Decode(&respJSON)
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msgf("error decoding JSON sitemap for %s.", urlPrefix)
		return s8, err
	}

	JSONOutput, err := utils.RunGoJQQuery(respJSON, query)
	if err != nil {
		log8.BaseLogger.Error().Msgf("error running 'jq' filter in `GetSitemapByURLPrefix`")
		return nil, nil
	}
	b, err := json.Marshal(JSONOutput)
	if err != nil {
		log8.BaseLogger.Debug().Stack().Msg(err.Error())
		log8.BaseLogger.Warn().Msgf("error with Marshal function. Origing: the Burp sitemap JSON object after applying 'jq' filter response for the URL: %s", urlPrefix)
		return nil, err

	}
	err = json.Unmarshal(b, &s8)
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		return nil, nil
	}
	//set hash for all resources found
	s8.SetHash()
	//uniq resources
	s8.Uniq()
	return s8, err
}

func (m *Controller8Burpmate) SendSitemap(sitemap *model8.Sitemap8) {

	proxy, _ := url.Parse(m.BurpProxyLocation)

	var myClient = &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			Proxy:           http.ProxyURL(proxy)},
		Timeout: 10 * time.Second,
	}
	for _, r8 := range sitemap.Sitemap {
		rawRequestExist := r8.RawRequest != ""
		if rawRequestExist {
			b := bufio.NewReader(strings.NewReader(r8.RawRequest))
			req, err := http.ReadRequest(b)
			if err != nil {
				rawRequestExist = false
			} else {
				u, err := url.Parse(r8.Endpoint)
				if err != nil {
					rawRequestExist = false
				}
				req.URL = u
				req.RequestURI = ""
				_, err = myClient.Do(req)
				if err != nil {
					rawRequestExist = false
				}
			}
		}
		if !rawRequestExist {
			myClient.Get(r8.Endpoint)
		}
	}
}

// cat burpmate.sitemap.drvpn.com.au.json| jq '.messages | map({endpoint:.url, method:.method, parameters: [.parameters[] | select(.type == "PARAM_URL" or .type == "PARAM_BODY") | .name] | sort})'
// cat burpmate.sitemap.downtoearth.kubota.com.au.443.json | jq '.messages[].url | sub("(?<x>[^/]+[^:]+):\\d+(?<y>.*)"; "\(.x)\(.y)"; "gx")'
// cat burpmate.sitemap.kubota.com.au.json | jq 'if (.messages[0].port == 443) then .messages | map({endpoint:.url | sub("(?<x>^[^/]+//[^:]+):\\d{3}(?<y>.*)"; "\(.x)\(.y)"; "gx"), method:.method, parameters: [.parameters[] | select(.type == "PARAM_URL" or .type == "PARAM_BODY") | .name] | sort}) else .messages | map({endpoint:.url, method:.method, parameters: [.parameters[] | select(.type == "PARAM_URL" or .type == "PARAM_BODY") | .name] | sort}) end'

// Numate
// cat result-2024-2-9-18-46-143480720636 | jq --slurp '. | group_by(.host) | map({host: first.host,per_host:(group_by(.port) | map({port: first.port, per_port:(group_by(.info.severity) | map({severity: first.info.severity, per_severity:(group_by(.template)|map({template: first.template,type:first.type,info:first.info.name, description:first.info.description, found:first.\"matched-at\"}))}))}))})'
