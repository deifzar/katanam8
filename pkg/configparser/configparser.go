package configparser

import (
	// "log"
	"log"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// type Config struct {
// 	KATANAM8 struct {
// 		// BurpAPILocation URL location
// 		BurpAPILocation string `yaml:"BurpAPILocation"`
// 		// BurpProxyLocation URL location
// 		BurpProxyLocation string `yaml:"BurpProxyLocation"`
// 		// URLs contains a list of URLs for crawling
// 		URLs []string `yaml:"URLs"`
// 		// Resume the scan from the state stored in the resume config file
// 		Resume string `yaml:"Resume"`
// 		// Scope contains a list of regexes for in-scope URLS
// 		Scope []string `yaml:"Scope"`
// 		// OutOfScope contains a list of regexes for out-scope URLS
// 		OutOfScope []string `yaml:"OutOfScope"`
// 		// NoScope disables host based default scope
// 		NoScope bool `yaml:"NoScope"`
// 		// DisplayOutScope displays out of scope items in results
// 		DisplayOutScope bool `yaml:"DisplayOutScope"`
// 		// ExtensionsMatch contains extensions to match explicitly
// 		ExtensionsMatch []string `yaml:"ExtensionsMatch"`
// 		// ExtensionFilter contains additional items for filter list
// 		ExtensionFilter []string `yaml:"ExtensionFilter"`
// 		// OutputMatchCondition is the condition to match output
// 		OutputMatchCondition string `yaml:"OutputMatchCondition"`
// 		// OutputFilterCondition is the condition to filter output
// 		OutputFilterCondition string `yaml:"OutputFilterCondition"`
// 		// MaxDepth is the maximum depth to crawl
// 		MaxDepth int `yaml:"MaxDepth"`
// 		// BodyReadSize is the maximum size of response body to read
// 		BodyReadSize int `yaml:"BodyReadSize"`
// 		// Timeout is the time to wait for request in seconds
// 		Timeout int `yaml:"Timeout"`
// 		// CrawlDuration is the duration in seconds to crawl target from
// 		CrawlDuration string `yaml:"CrawlDuration"`
// 		// Delay is the delay between each crawl requests in seconds
// 		Delay int `yaml:"Delay"`
// 		// RateLimit is the maximum number of requests to send per second
// 		RateLimit int `yaml:"RateLimit"`
// 		// Retries is the number of retries to do for request
// 		Retries int `yaml:"Retries"`
// 		// RateLimitMinute is the maximum number of requests to send per minute
// 		RateLimitMinute int `yaml:"RateLimitMinute"`
// 		// Concurrency is the number of concurrent crawling goroutines
// 		Concurrency int `yaml:"Concurrency"`
// 		// Parallelism is the number of urls processing goroutines
// 		Parallelism int `yaml:"Parallelism"`
// 		// FormConfig is the path to the form configuration file
// 		FormConfig string `yaml:"FormConfig"`
// 		// Proxy is the URL for the proxy server
// 		Proxy string `yaml:"Proxy"`
// 		// Strategy is the crawling strategy. depth-first or breadth-first
// 		Strategy string `yaml:"Strategy"`
// 		// FieldScope is the scope field for default DNS scope
// 		FieldScope string `yaml:"FieldScope"`
// 		// OutputFile is the file to write output to
// 		OutputFile string `yaml:"OutputFile"`
// 		// KnownFiles enables crawling of knows files like robots.txt, sitemap.xml, etc
// 		KnownFiles string `yaml:"KnownFiles"`
// 		// Fields is the fields to format in output
// 		Fields string `yaml:"Fields"`
// 		// StoreFields is the fields to store in separate per-host files
// 		StoreFields string `yaml:"StoreFields"`
// 		// FieldConfig is the path to the custom field configuration file
// 		FieldConfig string `yaml:"FieldConfig"`
// 		// NoColors disables coloring of response output
// 		NoColors bool `yaml:"NoColors"`
// 		// JSON enables writing output in JSON format
// 		JSON bool `yaml:"JSON"`
// 		// Silent shows only output
// 		Silent bool `yaml:"Silent"`
// 		// Verbose specifies showing verbose output
// 		Verbose bool `yaml:"Verbose"`
// 		// Version enables showing of crawler version
// 		Version bool `yaml:"Version"`
// 		// ScrapeJSResponses enables scraping of relative endpoints from javascript
// 		ScrapeJSResponses bool `yaml:"ScrapeJSResponses"`
// 		// ScrapeJSLuiceResponses enables scraping of endpoints from javascript using jsluice
// 		ScrapeJSLuiceResponses bool `yaml:"ScrapeJSLuiceResponses"`
// 		// CustomHeaders is a list of custom headers to add to request
// 		CustomHeaders []string `yaml:"CustomHeaders"`
// 		// Headless enables headless scraping
// 		Headless bool `yaml:"Headless"`
// 		// AutomaticFormFill enables optional automatic form filling and submission
// 		AutomaticFormFill bool `yaml:"AutomaticFormFill"`
// 		// FormExtraction enables extraction of form, input, textarea & select elements
// 		FormExtraction bool `yaml:"FormExtraction"`
// 		// UseInstalledChrome skips chrome install and use local instance
// 		UseInstalledChrome bool `yaml:"UseInstalledChrome"`
// 		// ShowBrowser specifies whether the show the browser in headless mode
// 		ShowBrowser bool `yaml:"ShowBrowser"`
// 		// HeadlessOptionalArguments specifies optional arguments to pass to Chrome
// 		HeadlessOptionalArguments []string `yaml:"HeadlessOptionalArguments"`
// 		// HeadlessNoSandbox specifies if chrome should be start in --no-sandbox mode
// 		HeadlessNoSandbox bool `yaml:"HeadlessNoSandbox"`
// 		// SystemChromePath : Specify the chrome binary path for headless crawling
// 		SystemChromePath string `yaml:"SystemChromePath"`
// 		// ChromeWSUrl : Specify the Chrome debugger websocket url for a running Chrome instance to attach to
// 		ChromeWSUrl string `yaml:"ChromeWSUrl"`
// 		// OnResult allows callback function on a result
// 		// OnResult OnResultCallback
// 		// StoreResponse specifies if katana should store http requests/responses
// 		StoreResponse bool `yaml:"StoreResponse"`
// 		// StoreResponseDir specifies if katana should use a custom directory to store http requests/responses
// 		StoreResponseDir string `yaml:"StoreResponseDir"`
// 		// OmitRaw omits raw requests/responses from the output
// 		OmitRaw bool `yaml:"OmitRaw"`
// 		// OmitBody omits the response body from the output
// 		OmitBody bool `yaml:"OmitBody"`
// 		// ChromeDataDir : 	Specify the --user-data-dir to chrome binary to preserve sessions
// 		ChromeDataDir string `yaml:"ChromeDataDir"`
// 		// HeadlessNoIncognito specifies if chrome should be started without incognito mode
// 		HeadlessNoIncognito bool `yaml:"HeadlessNoIncognito"`
// 		// XhrExtraction extract xhr requests
// 		XhrExtraction bool `yaml:"XhrExtraction"`
// 		// HealthCheck determines if a self-healthcheck should be performed
// 		HealthCheck bool `yaml:"HealthCheck"`
// 		// ErrorLogFile specifies a file to write with the errors of all requests
// 		ErrorLogFile string `yaml:"ErrorLogFile"`
// 		// Resolvers contains custom resolvers
// 		Resolvers []string `yaml:"Resolvers"`
// 		// OutputMatchRegex is the regex to match output url
// 		OutputMatchRegex []string `yaml:"OutputMatchRegex"`
// 		// OutputFilterRegex is the regex to filter output url
// 		OutputFilterRegex []string `yaml:"OutputFilterRegex"`
// 		// FilterRegex is the slice regex to filter url
// 		FilterRegex []*regexp.Regexp `yaml:"FilterRegex"`
// 		// MatchRegex is the slice regex to match url
// 		MatchRegex []*regexp.Regexp `yaml:"MatchRegex"`
// 		//DisableUpdateCheck disables automatic update check
// 		DisableUpdateCheck bool `yaml:"DisableUpdateCheck"`
// 		//IgnoreQueryParams ignore crawling same path with different query-param values
// 		IgnoreQueryParams bool `yaml:"IgnoreQueryParams"`
// 		// Debug
// 		Debug bool `yaml:"Debug"`
// 		// TlsImpersonate enables experimental tls ClientHello randomization for standard crawler
// 		TlsImpersonate bool `yaml:"TlsImpersonate"`
// 		//DisableRedirects disables the following of redirects
// 		DisableRedirects bool `yaml:"DisableRedirects"`
// 		// The sitemap final result
// 	} `yaml:"KATANAM8"`

// 	DatabaseConfig struct {
// 		Location string `yaml:"location"`
// 		Port     int    `yaml:"port"`
// 		Database string `yaml:"database"`
// 		Username string `yaml:"username"`
// 		Password string `yaml:"password"`
// 	} `yaml:"DatabaseConfig"`
// }

// func ParseConfig(path string) (*Config, error) {
// 	// Read file data
// 	data, err := os.ReadFile(path)
// 	if err != nil {
// 		// log.Fatalf("error: %v", err)
// 		return nil, err
// 	}

// 	// Initialize configuration
// 	var config *Config

// 	// Unmarshal YAML data into Config struct
// 	err = yaml.Unmarshal(data, &config)
// 	if err != nil {
// 		// log.Fatalf("error: %v", err)
// 		return nil, err
// 	}
// 	return config, nil
// }

func InitConfigParser() (*viper.Viper, error) {
	var err error
	v := viper.New()
	v.AddConfigPath("./configs")
	v.SetConfigType("yaml")
	v.SetConfigName("configuration")
	v.OnConfigChange(func(e fsnotify.Event) {
		log.Println("Config file has changed:", e.Name)
	})
	v.WatchConfig()
	// If a config file is found, read it in.
	err = v.ReadInConfig()
	return v, err
}
