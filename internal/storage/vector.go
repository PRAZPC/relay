package storage

import (
	"errors"
	"math"
	"sort"
)

// VectorIndex holds vectors of a common dimension.
type VectorIndex map[string][]float64

type VectorMatch struct {
	Member string
	Score  float64
}

// AddVector takes ownership of coordinates and adds or replaces a member.
func (db *DB) AddVector(key, member string, coordinates []float64) (bool, error) {
	index, err := db.vectors(key)
	if err != nil {
		return false, err
	}
	if index == nil {
		index = make(VectorIndex)
	}
	if err := checkDimension(index, coordinates); err != nil {
		return false, err
	}
	_, existed := index[member]
	index[member] = coordinates
	db.Set(key, Value{Type: TypeVector, Data: index})
	return !existed, nil
}

func (db *DB) GetVector(key, member string) ([]float64, error) {
	index, err := db.vectors(key)
	return index[member], err
}

func (db *DB) RemoveVectors(key string, members []string) (int, error) {
	index, err := db.vectors(key)
	if err != nil || index == nil {
		return 0, err
	}
	before := len(index)
	for _, member := range members {
		delete(index, member)
	}
	if len(index) == 0 {
		db.Delete(key)
	} else {
		db.Set(key, Value{Type: TypeVector, Data: index})
	}
	return before - len(index), nil
}

func (db *DB) SearchVectors(key string, query []float64, count int) ([]VectorMatch, error) {
	index, err := db.vectors(key)
	if err != nil {
		return nil, err
	}
	if err := checkDimension(index, query); err != nil {
		return nil, err
	}
	queryScale, queryNorm := vectorNorm(query)
	matches := make([]VectorMatch, 0, min(count, len(index)))
	for member, vector := range index {
		scale, norm := vectorNorm(vector)
		var dot float64
		for i, coordinate := range vector {
			dot += (coordinate / scale) * (query[i] / queryScale)
		}
		match := VectorMatch{Member: member, Score: max(-1, min(1, dot/(norm*queryNorm)))}
		index := sort.Search(len(matches), func(i int) bool {
			prior := matches[i]
			return match.Score > prior.Score || (match.Score == prior.Score && match.Member < prior.Member)
		})
		if index == count {
			continue
		}
		if len(matches) < count {
			matches = append(matches, VectorMatch{})
		}
		copy(matches[index+1:], matches[index:])
		matches[index] = match
	}
	return matches, nil
}

func (db *DB) vectors(key string) (VectorIndex, error) {
	value, exists, err := db.Get(key)
	if err != nil || !exists {
		return nil, err
	}
	index, ok := value.Data.(VectorIndex)
	if !ok {
		return nil, ErrWrongType
	}
	return index, nil
}

func checkDimension(index VectorIndex, coordinates []float64) error {
	for _, vector := range index {
		if len(vector) != len(coordinates) {
			return errors.New("vector dimension does not match index")
		}
		break
	}
	return nil
}

// Scale before summing to avoid overflow and underflow.
func vectorNorm(vector []float64) (float64, float64) {
	var scale float64
	for _, coordinate := range vector {
		scale = max(scale, math.Abs(coordinate))
	}
	var sum float64
	for _, coordinate := range vector {
		normalized := coordinate / scale
		sum += normalized * normalized
	}
	return scale, math.Sqrt(sum)
}
