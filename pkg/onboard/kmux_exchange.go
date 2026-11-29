package onboard

import (
	"sort"
	"strings"
)

func (cc *ClusterConfig) rmqExchangeJoinFlags() string {
	streams := make([]string, 0, len(cc.RMQExchanges))
	for stream := range cc.RMQExchanges {
		streams = append(streams, stream)
	}
	sort.Strings(streams)

	// Single quotes keep custom values literal when the join command is pasted into a shell.
	quote := func(value string) string {
		return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
	}
	var flags string
	for _, stream := range streams {
		exchange := cc.RMQExchanges[stream]
		if exchange.Name != "" {
			flags += " --" + stream + "-exchange=" + quote(exchange.Name)
		}
		if exchange.Type != "" {
			flags += " --" + stream + "-exchange-type=" + quote(exchange.Type)
		}
	}
	return flags
}
