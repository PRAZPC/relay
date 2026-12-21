package server

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/PRAZPC/relay/internal/cluster"
	"github.com/PRAZPC/relay/internal/protocol"
)

func (s *Server) clusterReply(args []string) *protocol.Frame {
	if len(s.cfg.ClusterNodes) == 0 {
		return nil
	}
	if args[0] == "CLUSTER" {
		if len(args) == 3 && strings.EqualFold(args[1], "KEYSLOT") {
			reply := protocol.Frame{Type: ':', Value: []byte(strconv.Itoa(int(cluster.HashSlot(args[2]))))}
			return &reply
		}
		if len(args) != 2 || !strings.EqualFold(args[1], "SLOTS") {
			reply := errorFrame("ERR use CLUSTER SLOTS or CLUSTER KEYSLOT key")
			return &reply
		}
		ranges := s.cfg.ClusterSlotRanges()
		fields := make([]protocol.Frame, 0, len(ranges)*3)
		for _, slots := range ranges {
			for _, field := range []string{strconv.Itoa(int(slots.Start)), strconv.Itoa(int(slots.End)), slots.Owner} {
				fields = append(fields, protocol.Frame{Type: '$', Value: []byte(field)})
			}
		}
		return &protocol.Frame{Type: '*', Array: fields}
	}
	keys := commandKeys(args)
	if len(keys) == 0 {
		return nil
	}
	slot := cluster.HashSlot(keys[0])
	for _, key := range keys[1:] {
		if cluster.HashSlot(key) != slot {
			reply := errorFrame("CROSSSLOT keys do not share a slot")
			return &reply
		}
	}
	owner := s.cfg.ClusterSlotOwner(slot)
	if owner == s.cfg.AdvertisedAddress() {
		return nil
	}
	reply := errorFrame(fmt.Sprintf("MOVED %d %s", slot, owner))
	return &reply
}

func commandKeys(args []string) []string {
	if len(args) < 2 {
		return nil
	}
	switch args[0] {
	case "DEL", "EXISTS", "MGET":
		return args[1:]
	case "MSET":
		if len(args)%2 == 0 {
			return nil
		}
		keys := make([]string, 0, len(args)/2)
		for i := 1; i < len(args); i += 2 {
			keys = append(keys, args[i])
		}
		return keys
	case "GET", "SET", "TYPE", "TTL", "PTTL", "EXPIRE", "PEXPIRE", "PERSIST",
		"INCR", "DECR", "APPEND", "STRLEN", "LPUSH", "RPUSH", "LPOP", "RPOP", "LRANGE", "LLEN",
		"SADD", "SREM", "SISMEMBER", "SMEMBERS", "SCARD", "HSET", "HGET", "HMGET", "HGETALL",
		"HDEL", "HEXISTS", "HLEN", "ZADD", "ZREM", "ZSCORE", "ZRANK", "ZRANGE", "ZCARD",
		"VADD", "VGET", "VREM", "VSEARCH":
		return args[1:2]
	default:
		return nil
	}
}
