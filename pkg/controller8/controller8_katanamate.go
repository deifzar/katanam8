package controller8

import (
	"bufio"
	"database/sql"
	"deifzar/katanam8/pkg/cleanup8"
	"deifzar/katanam8/pkg/db8"
	"deifzar/katanam8/pkg/log8"
	"deifzar/katanam8/pkg/model8"
	"deifzar/katanam8/pkg/notification8"
	"deifzar/katanam8/pkg/orchestrator8"
	"deifzar/katanam8/pkg/utils"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/projectdiscovery/katana/pkg/engine/hybrid"
	"github.com/projectdiscovery/katana/pkg/output"
	"github.com/projectdiscovery/katana/pkg/types"
	timeutil "github.com/projectdiscovery/utils/time"
	"github.com/spf13/viper"

	"github.com/gofrs/uuid/v5"
)

type Controller8Katanamate struct {
	Db           *sql.DB
	Config       *viper.Viper
	Orch         orchestrator8.Orchestrator8Interface
	OutputResult map[string]*model8.Sitemap8
}

func NewController8Katanamate(db *sql.DB, cnfg *viper.Viper) Controller8KatanamateInterface {
	orch, err := orchestrator8.NewOrchestrator8()
	if err != nil {
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Fatal().Msg("Error initializing orchestrator8 in controller constructor")
	}
	// o := make(map[string]*model8.Sitemap8)
	return &Controller8Katanamate{Db: db, Config: cnfg, Orch: orch /*, OutputResult: o*/}
}

func (m *Controller8Katanamate) InitCrawlerOptions(e8 []model8.Endpoint8) (*types.CrawlerOptions, error) {
	var err error

	// Initialise out
	o := make(map[string]*model8.Sitemap8, len(e8))
	m.OutputResult = o
	// m.OutputResult = make(map[string]*model8.Sitemap8, len(e8))
	for _, e := range e8 {
		m.OutputResult[e.Endpoint] = &model8.Sitemap8{}
	}

	currenttime := time.Now()
	suffix := fmt.Sprintf("%d-%d-%d-%d-%d", currenttime.Year(), currenttime.Month(), currenttime.Day(), currenttime.Hour(), currenttime.Minute())
	pathOutput := "./tmp/result-" + suffix + ".json"
	pathError := "./tmp/error-" + suffix + ".json"

	optionsKatana := &types.Options{
		// hardcoded file path
		OutputFile: pathOutput,
		//
		// hardcoded file path
		ErrorLogFile: pathError,
		//
		//
		URLs:                      m.Config.GetStringSlice("KATANAM8.URLs"),
		Resume:                    m.Config.GetString("KATANAM8.Resume"),
		Scope:                     m.Config.GetStringSlice("KATANAM8.Scope"),
		OutOfScope:                m.Config.GetStringSlice("KATANAM8.OutOfScope"),
		NoScope:                   m.Config.GetBool("KATANAM8.NoScope"),
		DisplayOutScope:           m.Config.GetBool("KATANAM8.DisplayOutScope"),
		ExtensionsMatch:           m.Config.GetStringSlice("KATANAM8.ExtensionsMatch"),
		ExtensionFilter:           m.Config.GetStringSlice("KATANAM8.ExtensionFilter"),
		OutputMatchCondition:      m.Config.GetString("KATANAM8.OutputMatchCondition"),
		OutputFilterCondition:     m.Config.GetString("KATANAM8.OutputFilterCondition"),
		MaxDepth:                  m.Config.GetInt("KATANAM8.MaxDepth"),
		BodyReadSize:              math.MaxInt,
		Timeout:                   m.Config.GetInt("KATANAM8.Timeout"),
		CrawlDuration:             0,
		Delay:                     m.Config.GetInt("KATANAM8.Delay"),
		RateLimit:                 m.Config.GetInt("KATANAM8.RateLimit"),
		Retries:                   m.Config.GetInt("KATANAM8.Retries"),
		RateLimitMinute:           m.Config.GetInt("KATANAM8.RateLimitMinute"),
		Concurrency:               m.Config.GetInt("KATANAM8.Concurrency"),
		Parallelism:               m.Config.GetInt("KATANAM8.Parallelism"),
		FormConfig:                m.Config.GetString("KATANAM8.FormConfig"),
		Proxy:                     m.Config.GetString("KATANAM8.Proxy"),
		Strategy:                  m.Config.GetString("KATANAM8.Strategy"),
		FieldScope:                m.Config.GetString("KATANAM8.FieldScope"),
		KnownFiles:                m.Config.GetString("KATANAM8.KnownFiles"),
		Fields:                    m.Config.GetString("KATANAM8.Fields"),
		StoreFields:               m.Config.GetString("KATANAM8.StoreFields"),
		FieldConfig:               m.Config.GetString("KATANAM8.FieldConfig"),
		NoColors:                  m.Config.GetBool("KATANAM8.NoColors"),
		JSON:                      m.Config.GetBool("KATANAM8.JSON"),
		Silent:                    m.Config.GetBool("KATANAM8.Silent"),
		Verbose:                   m.Config.GetBool("KATANAM8.Verbose"),
		Version:                   m.Config.GetBool("KATANAM8.Version"),
		ScrapeJSResponses:         m.Config.GetBool("KATANAM8.ScrapeJSResponses"),
		ScrapeJSLuiceResponses:    m.Config.GetBool("KATANAM8.ScrapeJSLuiceResponses"),
		CustomHeaders:             m.Config.GetStringSlice("KATANAM8.CustomHeaders"),
		Headless:                  m.Config.GetBool("KATANAM8.Headless"),
		AutomaticFormFill:         m.Config.GetBool("KATANAM8.AutomaticFormFill"),
		FormExtraction:            m.Config.GetBool("KATANAM8.FormExtraction"),
		UseInstalledChrome:        m.Config.GetBool("KATANAM8.UseInstalledChrome"),
		ShowBrowser:               m.Config.GetBool("KATANAM8.ShowBrowser"),
		HeadlessOptionalArguments: m.Config.GetStringSlice("KATANAM8.HeadlessOptionalArguments"),
		HeadlessNoSandbox:         m.Config.GetBool("KATANAM8.HeadlessNoSandbox"),
		SystemChromePath:          m.Config.GetString("KATANAM8.SystemChromePath"),
		ChromeWSUrl:               m.Config.GetString("KATANAM8.ChromeWSUrl"),
		StoreResponse:             m.Config.GetBool("KATANAM8.StoreResponse"),
		StoreResponseDir:          m.Config.GetString("KATANAM8.StoreResponseDir"),
		OmitRaw:                   m.Config.GetBool("KATANAM8.OmitRaw"),
		OmitBody:                  m.Config.GetBool("KATANAM8.OmitBody"),
		ChromeDataDir:             m.Config.GetString("KATANAM8.ChromeDataDir"),
		HeadlessNoIncognito:       m.Config.GetBool("KATANAM8.HeadlessNoIncognito"),
		XhrExtraction:             m.Config.GetBool("KATANAM8.XhrExtraction"),
		HealthCheck:               m.Config.GetBool("KATANAM8.HealthCheck"),
		Resolvers:                 m.Config.GetStringSlice("KATANAM8.Resolvers"),
		OutputMatchRegex:          m.Config.GetStringSlice("KATANAM8.OutputMatchRegex"),
		OutputFilterRegex:         m.Config.GetStringSlice("KATANAM8.OutputFilterRegex"),
		// FilterRegex:               []*regexp.Regexp{m.Config.Get("KATANAM8.FilterRegex")},
		// MatchRegex:                []*regexp.Regexp{m.Config.Get("KATANAM8.MatchRegex")},
		DisableUpdateCheck: m.Config.GetBool("KATANAM8.DisableUpdateCheck"),
		IgnoreQueryParams:  m.Config.GetBool("KATANAM8.IgnoreQueryParams"),
		Debug:              m.Config.GetBool("KATANAM8.Debug"),
		TlsImpersonate:     m.Config.GetBool("KATANAM8.TlsImpersonate"),
		DisableRedirects:   m.Config.GetBool("KATANAM8.DisableRedirects"),
	}
	if m.Config.GetString("KATANAM8.CrawlDuration") != "" {
		optionsKatana.CrawlDuration, err = timeutil.ParseDuration(m.Config.GetString("KATANAM8.CrawlDuration"))
		if err != nil {
			log8.BaseLogger.Debug().Msg(err.Error())
			return nil, err
		}
	}

	optionsKatana.OnResult = func(result output.Result) {
		u, err := url.Parse(result.Request.URL)
		if err != nil {
			log8.BaseLogger.Debug().Msg(err.Error())
			log8.BaseLogger.Error().Msg("Error parsing the URL from Katana result.")
			return
		}
		indexSitemap := u.Scheme + "://" + u.Host
		var rawRequestExist bool
		if rawRequestExist = result.Request.Raw != ""; rawRequestExist {
			b := bufio.NewReader(strings.NewReader(result.Request.Raw))
			req, err := http.ReadRequest(b)
			if err != nil {
				log8.BaseLogger.Debug().Msg(err.Error())
				log8.BaseLogger.Warn().Msg("Katana result: Something wrong happened with the HTTP Raw Request.")
				rawRequestExist = false
			} else {
				err = req.ParseForm()
				if err != nil {
					log8.BaseLogger.Debug().Msg(err.Error())
					log8.BaseLogger.Warn().Msg("Katana result: Something wrong happened when parsing the HTTP Form")
					rawRequestExist = false
				} else {
					paramnames := make([]string, 0, len(req.Form))
					for k := range req.Form {
						paramnames = append(paramnames, k)
					}
					r8 := model8.Resource8{
						Endpoint:   result.Request.URL,
						Method:     result.Request.Method,
						Parameters: paramnames,
						RawRequest: result.Request.Raw,
					}
					r8.SetHash()
					m.OutputResult[indexSitemap].AddResource8(r8)
					// s := m.OutputResult[indexSitemap]
					// s.Sitemap = s.AddResource8(r8)
					// m.OutputResult[indexSitemap] = s
				}
			}
		}
		if !rawRequestExist {
			params := u.Query()
			paramnames := make([]string, 0, len(params))
			for k := range params {
				paramnames = append(paramnames, k)
			}
			r8 := model8.Resource8{
				Endpoint:   result.Request.URL,
				Method:     result.Request.Method,
				Parameters: paramnames,
				RawRequest: "",
			}
			r8.SetHash()
			m.OutputResult[indexSitemap].AddResource8(r8)
			// s := m.OutputResult[indexSitemap]
			// s.Sitemap = s.AddResource8(r8)
			// m.OutputResult[indexSitemap] = s
		}
	}

	crawlerOptions, err := types.NewCrawlerOptions(optionsKatana)
	return crawlerOptions, err
}

func (m *Controller8Katanamate) KatanamateScan(c *gin.Context) {
	// Clean up old files in tmp directory (older than 24 hours)
	cleanup := cleanup8.NewCleanup8()
	if err := cleanup.CleanupDirectory("tmp", 24*time.Hour); err != nil {
		log8.BaseLogger.Error().Err(err).Msg("Failed to cleanup tmp directory")
		// Don't return error here as cleanup failure shouldn't prevent startup
	}
	// Extract delivery tag from request header (set by RabbitMQ handler)
	deliveryTagStr := c.GetHeader("X-RabbitMQ-Delivery-Tag")
	var deliveryTag uint64
	if deliveryTagStr != "" {
		if tag, err := strconv.ParseUint(deliveryTagStr, 10, 64); err == nil {
			deliveryTag = tag
			log8.BaseLogger.Debug().Msgf("Scan triggered via RabbitMQ (deliveryTag: %d)", deliveryTag)
		}
	}
	// Check that RabbitMQ relevant Queue is available.
	// If relevant queue does not exist, inform the user that there is one Naabum8 running at this moment and advise the user to wait for the latest results.
	queue_consumer := m.Config.GetStringSlice("ORCHESTRATORM8.katanam8.Queue")
	qargs_consumer := m.Config.GetStringMap("ORCHESTRATORM8.katanam8.Queue-arguments")
	publishingdetails := m.Config.GetStringSlice("ORCHESTRATORM8.katanam8.Publisher")
	if m.Orch.ExistQueue(queue_consumer[1], qargs_consumer) {
		DB := m.Db
		endpoint8 := db8.NewDb8Endpoint8(DB)
		e8, err := endpoint8.GetAllHTTPEndpoints()
		if err != nil {
			// move on and call num8 scan
			log8.BaseLogger.Debug().Msg(err.Error())
			log8.BaseLogger.Error().Msg("HTTP 500 Response -  Katanam8 Scan failed. Something wrong happened when fetching the endpoints.")
			m.handleNotificationErrorOnFullscan(true, "KatanamateScan -  Something wrong happened when fetching the endpoints", "normal")
			// ACK the message since we're not going to retry
			if deliveryTag > 0 {
				m.Orch.AckScanCompletion(deliveryTag, true) // Mark as "completed" even though it failed early
				// OR use: m.Orch.NackScanMessage(deliveryTag, false) // Don't requeue - permanent failure
			}
			c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan failed. Something wrong happened when fetching the endpoints."})
			return
		}
		if len(e8) < 1 {
			// move on and call num8 scan
			log8.BaseLogger.Info().Msg("Katanam8 Scans API call success. No targets in scope.")
			m.Orch.PublishToExchange(publishingdetails[0], publishingdetails[1], nil, publishingdetails[2])
			// ACK the message since we're not going to retry
			if deliveryTag > 0 {
				m.Orch.AckScanCompletion(deliveryTag, true) // Mark as "completed" even though it failed early
				// OR use: m.Orch.NackScanMessage(deliveryTag, false) // Don't requeue - permanent failure
			}
			c.JSON(http.StatusOK, gin.H{"msg": "Katanam8 Scans API call success. Check notifications for scan updates."})
			return
		}
		crawlerOptions, err := m.InitCrawlerOptions(e8)
		if err != nil {
			// move on and call num8 scan
			log8.BaseLogger.Debug().Msg(err.Error())
			log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan failed - Init crawler")
			m.handleNotificationErrorOnFullscan(true, "KatanamateScan - Something wrong with: Init crawler", "normal")
			// ACK the message since we're not going to retry
			if deliveryTag > 0 {
				m.Orch.AckScanCompletion(deliveryTag, true) // Mark as "completed" even though it failed early
				// OR use: m.Orch.NackScanMessage(deliveryTag, false) // Don't requeue - permanent failure
			}
			c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan failed - Init crawler."})
			return
		}
		err = m.Orch.ActivateConsumerByService("katanam8")
		if err != nil {
			// move on and call num8 scan
			log8.BaseLogger.Fatal().Msg("HTTP 500 Response - Katanam8 scans failed - Error bringing up the RabbitMQ queues for the Katanam8 service.")
			m.handleNotificationErrorOnFullscan(true, "KatanamateScan - Error bringing up the RabbitMQ queues", "normal")
			// ACK the message since we're not going to retry
			if deliveryTag > 0 {
				m.Orch.AckScanCompletion(deliveryTag, true) // Mark as "completed" even though it failed early
				// OR use: m.Orch.NackScanMessage(deliveryTag, false) // Don't requeue - permanent failure
			}
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "msg": "Katanam8 Scans failed. Error bringing up the RabbitMQ queues for the Katanam8 service."})
			return
		}
		c.JSON(http.StatusOK, gin.H{"msg": "Katanam8 Scans API call success. Check notifications for scan updates."})
		log8.BaseLogger.Info().Msg("Katanam8 Scans API call success.")
		// run scan
		go m.RunKatanamate(true, e8, crawlerOptions, deliveryTag)
	} else {
		// move on and call num8 scan
		log8.BaseLogger.Error().Msg("Katanam8 Scan API call forbidden")
		m.handleNotificationErrorOnFullscan(true, "KatanamateScan - Launching Katanam8 Scan is not possible at this moment due to non-existent RabbitMQ queues", "normal")
		// If this was a RabbitMQ-triggered scan, NACK it since we can't process
		if deliveryTag > 0 {
			m.Orch.NackScanMessage(deliveryTag, false) // Don't requeue - permanent config issue
		}
		c.JSON(http.StatusForbidden, gin.H{"status": "forbidden", "msg": "Katanam8 Scans failed - Launching Katanam8 Scan is not possible at this moment due to non-existent RabbitMQ queues."})
		return
	}
}

func (m *Controller8Katanamate) KatanamateDomain(c *gin.Context) {
	// Clean up old files in tmp directory (older than 24 hours)
	cleanup := cleanup8.NewCleanup8()
	if err := cleanup.CleanupDirectory("tmp", 24*time.Hour); err != nil {
		log8.BaseLogger.Error().Err(err).Msg("Failed to cleanup tmp directory")
		// Don't return error here as cleanup failure shouldn't prevent startup
	}
	DB := m.Db
	var uri model8.Domain8Uri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Domain failed - Check the URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katanam8 Scan Domain failed - Check URL parameters")
		return
	}
	endpoint8 := db8.NewDb8Endpoint8(DB)
	id, err := uuid.FromString(uri.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Domain failed - Check the UUID URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katana Scan Domain failed - Check UUID URL parameters")
		return
	}
	e8, err := endpoint8.GetAllHTTPByDomainID(id)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan Domain failed - Something wrong fetching the endpoints by domain in scope."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response -  Katana Scan Domain failed - Something wrong fetching the endpoints by domain in scope")
		return
	}
	crawlerOptions, err := m.InitCrawlerOptions(e8)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan Domain failed - Init crawler"})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan Domain failed - Init crawler")
		return
	}
	go m.RunKatanamate(false, e8, crawlerOptions, 0)
	c.JSON(http.StatusOK, gin.H{"msg": "OK! Katanam8 Scan Domain are about to commence."})
	log8.BaseLogger.Info().Msg("Katana Scan Domain running.")
}

func (m *Controller8Katanamate) KatanamateHostname(c *gin.Context) {
	// Clean up old files in tmp directory (older than 24 hours)
	cleanup := cleanup8.NewCleanup8()
	if err := cleanup.CleanupDirectory("tmp", 24*time.Hour); err != nil {
		log8.BaseLogger.Error().Err(err).Msg("Failed to cleanup tmp directory")
		// Don't return error here as cleanup failure shouldn't prevent startup
	}
	DB := m.Db
	var uri model8.Hostname8Uri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Hostname failed - Check the URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katanam8 Scan Hostname failed - Check URL parameters")
		return
	}
	endpoint8 := db8.NewDb8Endpoint8(DB)
	id, err := uuid.FromString(uri.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Hostname failed - Check the UUID URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katanam8 Scan Hostname failed - Check UUID URL parameters")
		return
	}
	e8, err := endpoint8.GetAllHTTPByHostnameID(id)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan hostname failed - Something wrong fetching the Endpoints"})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan hostname failed - Something wrong fetching the Endpoints")
		return
	}
	crawlerOptions, err := m.InitCrawlerOptions(e8)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan hostname failed - Init crawler"})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan hostname failed - Init crawler")
		return
	}
	go m.RunKatanamate(false, e8, crawlerOptions, 0)
	c.JSON(http.StatusOK, gin.H{"msg": "OK! Katanam8 Scan Hostname are about to commence."})
	log8.BaseLogger.Info().Msg("Katana Scan Hostname running.")
}

func (m *Controller8Katanamate) KatanamateEndpoint(c *gin.Context) {
	// Clean up old files in tmp directory (older than 24 hours)
	cleanup := cleanup8.NewCleanup8()
	if err := cleanup.CleanupDirectory("tmp", 24*time.Hour); err != nil {
		log8.BaseLogger.Error().Err(err).Msg("Failed to cleanup tmp directory")
		// Don't return error here as cleanup failure shouldn't prevent startup
	}
	DB := m.Db
	var uri model8.Endpoint8Uri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Endpoint failed - Check the URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katanam8 Scan Endpoint failed - Check URL parameters")
		return
	}
	endpoint8 := db8.NewDb8Endpoint8(DB)
	id, err := uuid.FromString(uri.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "msg": "Katanam8 Scan Endpoint failed - Check the UUID URL parameters."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 400 Response -  Katanam8 Scan Endpoint failed - Check UUID URL parameters.")
		return
	}
	e8, err := endpoint8.GetOneEndpointByID(id)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan Endpoint failed - Something wrong fetching the endpoint."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan Endpoint failed - Something wrong fetching the endpoint.")
		return
	}
	m.OutputResult = make(map[string]*model8.Sitemap8, 1)
	crawlerOptions, err := m.InitCrawlerOptions([]model8.Endpoint8{e8})
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"status": "error", "msg": "Katanam8 Scan Endpoint failed - Init crawler."})
		log8.BaseLogger.Debug().Msg(err.Error())
		log8.BaseLogger.Error().Msg("HTTP 500 Response - Katanam8 Scan Endpoint failed - Init crawler.")
		return
	}
	go m.RunKatanamate(false, []model8.Endpoint8{e8}, crawlerOptions, 0)
	c.JSON(http.StatusOK, gin.H{"msg": "OK! The crawling scans are about to commence."})
	log8.BaseLogger.Info().Msg("Katanam8 Scan Endpoint running.")
}

// handleNotificationErrorOnFullscan handles errors when fullscan is true by publishing to RabbitMQ and sending error notifications
func (m *Controller8Katanamate) handleNotificationErrorOnFullscan(fullscan bool, message string, urgency string) {
	if fullscan {
		publishingdetails := m.Config.GetStringSlice("ORCHESTRATORM8.katanam8.Publisher")
		m.Orch.PublishToExchange(publishingdetails[0], publishingdetails[1], nil, publishingdetails[2])
		notification8.PoolHelper.PublishSysErrorNotification(message, urgency, "katanam8")
		log8.BaseLogger.Info().Msg("Published message to RabbitMQ for next service (num8)")
	}
}

func (m *Controller8Katanamate) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"service":   "katanam8",
	})
}

func (m *Controller8Katanamate) ReadinessCheck(c *gin.Context) {
	dbHealthy := true
	rbHealthy := true
	if err := m.Db.Ping(); err != nil {
		log8.BaseLogger.Error().Err(err).Msg("Database ping failed during readiness check")
		dbHealthy = false
	}
	dbStatus := "unhealthy"
	if dbHealthy {
		dbStatus = "healthy"
	}

	queue_consumer := m.Config.GetStringSlice("ORCHESTRATORM8.katanam8.Queue")
	qargs_consumer := m.Config.GetStringMap("ORCHESTRATORM8.katanam8.Queue-arguments")

	if !m.Orch.ExistQueue(queue_consumer[1], qargs_consumer) || !m.Orch.ExistConsumersForQueue(queue_consumer[1], qargs_consumer) {
		rbHealthy = false
	}

	rbStatus := "unhealthy"
	if rbHealthy {
		rbStatus = "healthy"
	}

	if dbHealthy && rbHealthy {
		c.JSON(http.StatusOK, gin.H{
			"status":    "ready",
			"timestamp": time.Now().Format(time.RFC3339),
			"service":   "katanam8",
			"checks": gin.H{
				"database": dbStatus,
				"rabbitmq": rbStatus,
			},
		})
	} else {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":    "not ready",
			"timestamp": time.Now().Format(time.RFC3339),
			"service":   "katanam8",
			"checks": gin.H{
				"database": dbStatus,
				"rabbitmq": rbStatus,
			},
		})
	}
}

func (m *Controller8Katanamate) RunKatanamate(fullScan bool, e8 []model8.Endpoint8, cwo *types.CrawlerOptions, deliveryTag uint64) {
	var scanCompleted bool = false
	var scanFailed bool = false
	if fullScan {
		defer func() {
			// Recover from panic if any
			if r := recover(); r != nil {
				log8.BaseLogger.Error().Msgf("PANIC recovered in KatanaM8 scans: %v", r)
				scanCompleted = false
				scanFailed = true
			}
			var payload any = nil
			// call naabum8 scan
			if scanFailed {
				/* DO NOTHING - Message already published with handleNotificationErrorOnFullscan */
			} else {
				if !scanCompleted {
					payload = map[string]interface{}{
						"status":  "incomplete",
						"message": "KatanaM8 scan did not complete. Unexpected errors.",
					}
				} else {
					payload = map[string]interface{}{
						"status":  "complete",
						"message": "KatanaM8 scan run successfully!",
					}
				}
				publishingdetails := m.Config.GetStringSlice("ORCHESTRATORM8.katanam8.Publisher")
				err := m.Orch.PublishToExchange(publishingdetails[0], publishingdetails[1], payload, publishingdetails[2])
				if err != nil {
					log8.BaseLogger.Error().Msgf("Failed to publish to exchange: %v", err)
					// Retry once after brief delay
					time.Sleep(5 * time.Second)
					retryErr := m.Orch.PublishToExchange(publishingdetails[0], publishingdetails[1], payload, publishingdetails[2])
					if retryErr != nil {
						log8.BaseLogger.Error().Msgf("Retry failed: %v", retryErr)
						// Last resort: urgent notification
						notification8.PoolHelper.PublishSysErrorNotification(
							"CRITICAL: Failed to notify Num8 after KatanaM8 scan",
							"urgent",
							"katanam8",
						)
					} else {
						log8.BaseLogger.Info().Msg("Published message to RabbitMQ for next service (num8) - retry succeeded")
					}
				} else {
					log8.BaseLogger.Info().Msg("Published message to RabbitMQ for next service (num8)")
				}
			}
		}()
	}
	defer cwo.Close()
	controllerBurpmate := NewController8Burpmate(m.Config.GetString("KATANAM8.BurpAPILocation"), m.Config.GetString("KATANAM8.BurpProxyLocation"))
	crawler, err := hybrid.New(cwo)
	if err != nil {
		scanFailed = true
		log8.BaseLogger.Debug().Stack().Msg(err.Error())
		log8.BaseLogger.Error().Msg("Katanam8 scans initilisation error")
		m.handleNotificationErrorOnFullscan(fullScan, "RunKatanamate - initialising crawler has failed", "urgent")
		return
	}
	log8.BaseLogger.Info().Msg("Katanam8 scans are about to kick off")

	var wg sync.WaitGroup
	every3 := 0
	nURLs := len(e8)
	errorCount := 0
	var continueGoRoutineGroup bool
	if nURLs <= 3 {
		wg.Add(nURLs)
		continueGoRoutineGroup = false
	} else {
		wg.Add(3)
		continueGoRoutineGroup = true
	}
	for k := range e8 {
		every3++
		go func(u int) {
			defer wg.Done()
			log8.BaseLogger.Info().Msgf("launching a crawl scan for %s", e8[u].Endpoint)
			err = crawler.Crawl(e8[u].Endpoint)
			if err != nil {
				errorCount++
				log8.BaseLogger.Debug().Msg(err.Error())
				log8.BaseLogger.Warn().Msgf("crawling '%s' has stopped due to some errors", e8[u].Endpoint)
			} else {
				log8.BaseLogger.Info().Msgf("crawling '%s' has successfully concluded", e8[u].Endpoint)
				sitemapBurp, err := controllerBurpmate.GetSitemapByURLPrefix(e8[u].Endpoint)
				if err != nil {
					log8.BaseLogger.Debug().Msg(err.Error())
					log8.BaseLogger.Warn().Msgf("extracting old sitemap for '%s' triggered errors due to Burpmate API connection failures", e8[u].Endpoint)
				} else {
					// Merging Katana sitemap with Burpmate sitemap to return an unique Katana results8 slice.
					katanaSitemap := m.OutputResult[e8[u].Endpoint].Sitemap
					burpSitemap := sitemapBurp.Sitemap
					res8 := utils.Difference(katanaSitemap, burpSitemap)
					//Update final slice into OutputResult
					m.OutputResult[e8[u].Endpoint].Sitemap = res8
					// Request Burp HTTP Proxy
					if len(m.OutputResult[e8[u].Endpoint].Sitemap) > 0 {
						log8.BaseLogger.Info().Msgf("new endpoints found for '%s'. Let's update sitemap records in Burp ...", e8[u].Endpoint)
						controllerBurpmate.SendSitemap(m.OutputResult[e8[u].Endpoint])
					} else {
						log8.BaseLogger.Info().Msgf("no new endpoints found for '%s'", e8[u].Endpoint)
					}
					log8.BaseLogger.Info().Msgf("sitemap for '%s' has been updated successfully", e8[u].Endpoint)
				}
			}
		}(k)
		if continueGoRoutineGroup {
			if every3%3 == 0 {
				wg.Wait()
				if (every3 + 1) > (nURLs - 3) {
					wg.Add(nURLs - every3)
					continueGoRoutineGroup = false
				} else {
					wg.Add(3)
				}
			}
		}
	}
	if !continueGoRoutineGroup {
		wg.Wait()
	}
	if errorCount > 0 && errorCount == nURLs {
		scanFailed = true
		log8.BaseLogger.Error().Msgf("Katanam8 scans have concluded with errors")
		m.handleNotificationErrorOnFullscan(fullScan, "RunKatanamate - Katanam8 scans have concluded with errors", "urgent")
		return
	}
	// Scans have finished.
	scanCompleted = true
	log8.BaseLogger.Info().Msgf("Katanam8 scans have concluded successfully")
}
