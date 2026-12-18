package engine

import (
	"errors"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
)

// runCollection runs a validated read against the live database or a validated
// write against a private copy of its target key.
func runCollection(db *storage.DB, command string, args []string) (protocol.Frame, error) {
	key := args[0]
	switch command {
	case "LPUSH":
		return countReply(storage.NewListCmds(db).LPush(key, args[1:]))
	case "RPUSH":
		return countReply(storage.NewListCmds(db).RPush(key, args[1:]))
	case "LPOP", "RPOP":
		return popReply(storage.NewListCmds(db), command, args)
	case "LLEN":
		n, _, err := storage.NewListCmds(db).LLen(key)
		return countReply(n, err)
	case "SADD":
		return countReply(storage.NewSetCmds(db).SAdd(key, args[1:]))
	case "SREM":
		return countReply(storage.NewSetCmds(db).SRem(key, args[1:]))
	case "SISMEMBER":
		return boolReply(storage.NewSetCmds(db).SISMember(key, args[1]))
	case "SMEMBERS":
		return stringsReply(storage.NewSetCmds(db).SMembers(key))
	case "SCARD":
		n, _, err := storage.NewSetCmds(db).SCard(key)
		return countReply(n, err)
	case "HSET":
		return countReply(storage.NewHashCmds(db).HSet(key, args[1:]))
	case "HGET":
		value, found, err := storage.NewHashCmds(db).HGet(key, args[1])
		return optionalBulk(value, found), err
	case "HMGET", "HGETALL":
		return hashArray(storage.NewHashCmds(db), command, args)
	case "HDEL":
		return countReply(storage.NewHashCmds(db).HDel(key, args[1:]))
	case "HEXISTS":
		return boolReply(storage.NewHashCmds(db).HExists(key, args[1]))
	case "HLEN":
		n, _, err := storage.NewHashCmds(db).HLen(key)
		return countReply(n, err)
	case "ZADD":
		return addScores(storage.NewZSetCmds(db), args)
	case "ZREM":
		return countReply(storage.NewZSetCmds(db).ZRem(key, args[1:]))
	case "ZSCORE":
		score, found, err := storage.NewZSetCmds(db).ZScore(key, args[1])
		return optionalBulk(formatScore(score), found), err
	case "ZRANK":
		rank, found, err := storage.NewZSetCmds(db).ZRank(key, args[1])
		if !found {
			return optionalBulk("", false), err
		}
		return countReply(rank, err)
	case "ZCARD":
		n, _, err := storage.NewZSetCmds(db).ZCard(key)
		return countReply(n, err)
	case "LRANGE", "ZRANGE":
		return rangeReply(db, command, args)
	case "VADD", "VGET", "VREM", "VSEARCH":
		return runVector(db, command, args)
	default:
		return protocol.Frame{}, errors.New("unknown collection command")
	}
}

func popReply(list *storage.ListCmds, command string, args []string) (protocol.Frame, error) {
	count := 1
	if len(args) == 2 {
		var err error
		count, err = strconv.Atoi(args[1])
		if err != nil || count < 0 {
			return protocol.Frame{}, errors.New("pop count must be a nonnegative integer")
		}
	}
	values, err := list.Pop(args[0], count, command == "RPOP")
	if err != nil {
		return protocol.Frame{}, err
	}
	if len(args) == 2 {
		return stringsReply(values, nil)
	}
	if len(values) == 0 {
		return optionalBulk("", false), nil
	}
	return bulk(values[0]), nil
}

func hashArray(hash *storage.HashCmds, command string, args []string) (protocol.Frame, error) {
	if command == "HMGET" {
		values, err := hash.HMGet(args[0], args[1:])
		if err != nil {
			return protocol.Frame{}, err
		}
		frames := make([]protocol.Frame, 0, len(args)-1)
		for _, field := range args[1:] {
			value, found := values[field]
			frames = append(frames, optionalBulk(value, found))
		}
		return bulkArray(frames)
	}
	values, err := hash.HGetAll(args[0])
	if err != nil {
		return protocol.Frame{}, err
	}
	fields := make([]string, 0, len(values))
	for field := range values {
		fields = append(fields, field)
	}
	slices.Sort(fields)
	result := make([]string, 0, len(fields)*2)
	for _, field := range fields {
		result = append(result, field, values[field])
	}
	return stringsReply(result, nil)
}

func addScores(zset *storage.ZSetCmds, args []string) (protocol.Frame, error) {
	scores := make([]float64, 0, len(args)/2)
	members := make([]string, 0, len(args)/2)
	for i := 1; i < len(args); i += 2 {
		score, err := strconv.ParseFloat(args[i], 64)
		if err != nil || math.IsNaN(score) || math.IsInf(score, 0) {
			return protocol.Frame{}, errors.New("score must be a finite number")
		}
		scores = append(scores, score)
		members = append(members, args[i+1])
	}
	return countReply(zset.ZAdd(args[0], scores, members))
}

func rangeReply(db *storage.DB, command string, args []string) (protocol.Frame, error) {
	start, startErr := strconv.Atoi(args[1])
	stop, stopErr := strconv.Atoi(args[2])
	if startErr != nil || stopErr != nil {
		return protocol.Frame{}, errors.New("range indices must be integers")
	}
	if command == "LRANGE" {
		return stringsReply(storage.NewListCmds(db).LRange(args[0], start, stop))
	}
	zset := storage.NewZSetCmds(db)
	if len(args) == 3 {
		return stringsReply(zset.ZRange(args[0], start, stop, false))
	}
	if !strings.EqualFold(args[3], "WITHSCORES") {
		return protocol.Frame{}, errors.New("ZRANGE accepts only WITHSCORES after the range")
	}
	members, scores, err := zset.ZRangeWithScores(args[0], start, stop)
	if err != nil {
		return protocol.Frame{}, err
	}
	values := make([]string, 0, len(members)*2)
	for i, member := range members {
		values = append(values, member, formatScore(scores[i]))
	}
	return stringsReply(values, nil)
}

func formatScore(score float64) string { return strconv.FormatFloat(score, 'g', -1, 64) }

func countReply(n int, err error) (protocol.Frame, error) { return integer(int64(n)), err }

func boolReply(ok bool, err error) (protocol.Frame, error) {
	if ok {
		return integer(1), err
	}
	return integer(0), err
}

func optionalBulk(value string, found bool) protocol.Frame {
	if found {
		return bulk(value)
	}
	return protocol.Frame{Type: '$'}
}

func stringsReply(values []string, err error) (protocol.Frame, error) {
	if err != nil {
		return protocol.Frame{}, err
	}
	if len(values) > protocol.MaxArguments {
		return protocol.Frame{}, errors.New("collection reply exceeds protocol limits")
	}
	frames := make([]protocol.Frame, 0, len(values))
	for _, value := range values {
		frames = append(frames, bulk(value))
	}
	return bulkArray(frames)
}

func bulkArray(frames []protocol.Frame) (protocol.Frame, error) {
	size := 3 + len(strconv.Itoa(len(frames)))
	for _, frame := range frames {
		if frame.Value == nil {
			size += 5 // $-1 followed by CRLF.
		} else {
			size += 5 + len(strconv.Itoa(len(frame.Value))) + len(frame.Value)
		}
	}
	if size > protocol.MaxFrameBytes {
		return protocol.Frame{}, errors.New("array reply exceeds protocol limits")
	}
	return protocol.Frame{Type: '*', Array: frames}, nil
}
