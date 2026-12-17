package engine

import (
	"errors"
	"math"
	"strconv"

	"github.com/PRAZPC/relay/internal/protocol"
	"github.com/PRAZPC/relay/internal/storage"
)

func runVector(db *storage.DB, command string, args []string) (protocol.Frame, error) {
	key := args[0]
	switch command {
	case "VADD":
		vector, err := parseVector(args[2:])
		if err != nil {
			return protocol.Frame{}, err
		}
		return boolReply(db.AddVector(key, args[1], vector))
	case "VGET":
		vector, err := db.GetVector(key, args[1])
		if err != nil {
			return protocol.Frame{}, err
		}
		if vector == nil {
			return optionalBulk("", false), nil
		}
		values := make([]string, len(vector))
		for i, value := range vector {
			values[i] = formatScore(value)
		}
		return stringsReply(values, nil)
	case "VREM":
		return countReply(db.RemoveVectors(key, args[1:]))
	case "VSEARCH":
		count, err := strconv.Atoi(args[1])
		if err != nil || count < 1 || count > 100 {
			return protocol.Frame{}, errors.New("vector result count must be between 1 and 100")
		}
		vector, err := parseVector(args[2:])
		if err != nil {
			return protocol.Frame{}, err
		}
		matches, err := db.SearchVectors(key, vector, count)
		if err != nil {
			return protocol.Frame{}, err
		}
		values := make([]string, 0, len(matches)*2)
		for _, match := range matches {
			values = append(values, match.Member, formatScore(match.Score))
		}
		return stringsReply(values, nil)
	default:
		return protocol.Frame{}, errors.New("unknown vector command")
	}
}

func parseVector(args []string) ([]float64, error) {
	vector := make([]float64, len(args))
	var nonzero bool
	for i, arg := range args {
		value, err := strconv.ParseFloat(arg, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return nil, errors.New("vector coordinates must be finite numbers")
		}
		vector[i] = value
		nonzero = nonzero || value != 0
	}
	if !nonzero {
		return nil, errors.New("cosine similarity requires a nonzero vector")
	}
	return vector, nil
}
