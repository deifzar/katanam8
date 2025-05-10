package utils

import (
	"context"
	"deifzar/katanam8/pkg/log8"
	"deifzar/katanam8/pkg/model8"
	"encoding/json"
	"net"

	"github.com/itchyny/gojq"
)

func Difference(slice1, slice2 []model8.Resource8) []model8.Resource8 {
	// Create a map to hold the elements of slice2 for easy lookup
	lookupMap := make(map[string]bool)
	for _, item := range slice2 {
		lookupMap[string(item.Hash)] = true
	}

	// Iterate through slice1 and add elements that are not in slice2
	var result []model8.Resource8
	for _, item := range slice1 {
		if !lookupMap[string(item.Hash)] {
			result = append(result, item)
		}
	}

	return result
}

func RemoveDuplicatesResources8(slice []model8.Resource8) []model8.Resource8 {
	seen := make(map[string]bool)
	result := []model8.Resource8{}
	for _, r8 := range slice {
		val := string(r8.Hash)
		if _, ok := seen[val]; !ok {
			seen[val] = true
			result = append(result, r8)
		}
	}
	return result
}

func IsValidIPAddress(ip string) bool {
	ipAddress := net.ParseIP(ip)
	return ipAddress != nil
}

func RunGoJQQuery(JSONInput any, query *gojq.Query) (any, error) {
	var JSONOutput any
	iter := query.RunWithContext(context.Background(), JSONInput)
	for {
		v, ok := iter.Next()
		if !ok {
			break
		}
		if err, ok := v.(error); ok {
			if err, ok := err.(*gojq.HaltError); ok && err.Value() == nil {
				log8.BaseLogger.Debug().Stack().Msg(err.Error())
				log8.BaseLogger.Warn().Msg("NO HALT Error iterating JSON object after applying 'jq' filter")
				return nil, err
			}
			log8.BaseLogger.Debug().Stack().Msg(err.Error())
			log8.BaseLogger.Warn().Msg("HALT Error iterating the Burp sitemap JSON object after applying 'jq' filter")
		}
		b, err := json.Marshal(v)
		if err != nil {
			log8.BaseLogger.Debug().Stack().Msg(err.Error())
			log8.BaseLogger.Warn().Msgf("Error with Marshal function. Origing: JSON object after applying 'jq' filter")
			return nil, err
		}
		err = json.Unmarshal(b, &JSONOutput)
		if err != nil {
			log8.BaseLogger.Debug().Stack().Msg(err.Error())
			log8.BaseLogger.Warn().Msgf("Error with Unmarshing function. Origing: JSON object after applying 'jq' filter")
			return nil, err
		}
	}
	return JSONOutput, nil
}
