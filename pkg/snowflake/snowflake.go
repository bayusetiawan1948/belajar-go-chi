package snowflake

import (
	"errors"
	"sync"
	"time"
)

// Snowflake implements a simple Snowflake-like ID generator.
// Layout (from MSB -> LSB):
//
//	0 (sign bit) | 41 bits timestamp | 10 bits nodeID | 12 bits sequence
//
// Timestamp = milliseconds since custom epoch.
type Snowflake struct {
	mu          sync.Mutex
	epoch       int64 // custom epoch (ms)
	nodeID      int64 // [0..maxNode]
	sequence    int64 // [0..maxSeq]
	lastTs      int64 // last timestamp in ms
	maxNode     int64
	maxSequence int64
	timeShift   uint8
	nodeShift   uint8
}

// Errors
var (
	ErrNodeIDOutOfRange = errors.New("node id out of range")
)

// New creates a Snowflake generator.
// nodeID must be in range [0..(1<<nodeBits)-1].
// epoch is the custom epoch (time.Time) from which timestamps are counted (useful to keep values small).
// Example: epoch := time.Date(2020,1,1,0,0,0,0,time.UTC)
func New(nodeID int64, epoch time.Time) (*Snowflake, error) {
	const (
		timestampBits = 41
		nodeBits      = 10
		sequenceBits  = 12
	)
	maxNode := int64(-1) ^ (int64(-1) << nodeBits)    // (1<<nodeBits)-1
	maxSeq := int64(-1) ^ (int64(-1) << sequenceBits) // (1<<sequenceBits)-1

	if nodeID < 0 || nodeID > maxNode {
		return nil, ErrNodeIDOutOfRange
	}

	return &Snowflake{
		epoch:       epoch.UnixNano() / int64(time.Millisecond),
		nodeID:      nodeID,
		sequence:    0,
		lastTs:      -1,
		maxNode:     maxNode,
		maxSequence: maxSeq,
		timeShift:   uint8(nodeBits + sequenceBits), // shift timestamp left by nodeBits+sequenceBits
		nodeShift:   uint8(sequenceBits),            // shift node left by sequenceBits
	}, nil
}

// NowMS returns current time in milliseconds.
func NowMS() int64 {
	return time.Now().UnixNano() / int64(time.Millisecond)
}

// NextID generates next unique ID. It's safe for concurrent callers.
func (s *Snowflake) NextID() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	ts := NowMS() - s.epoch
	if ts < 0 {
		// time before epoch -- shouldn't happen normally; clamp to zero
		ts = 0
	}

	// clock moved backwards
	if ts < s.lastTs {
		// wait until lastTs or return error/handle differently
		// we'll busy-wait with small sleep to avoid spinning too hard
		for ts < s.lastTs {
			time.Sleep(time.Millisecond)
			ts = NowMS() - s.epoch
		}
	}

	if ts == s.lastTs {
		// same millisecond -> increment sequence
		s.sequence = (s.sequence + 1) & s.maxSequence
		if s.sequence == 0 {
			// sequence overflow in same ms -> wait next millisecond
			ts = s.waitNextMillisecond(s.lastTs)
		}
	} else {
		// new millisecond -> reset sequence
		s.sequence = 0
	}

	s.lastTs = ts

	id := (uint64(ts) << s.timeShift) |
		(uint64(s.nodeID) << s.nodeShift) |
		(uint64(s.sequence))

	return id
}

// waitNextMillisecond blocks until a new millisecond after lastTs and returns the new timestamp (ms).
func (s *Snowflake) waitNextMillisecond(last int64) int64 {
	ts := NowMS() - s.epoch
	for ts <= last {
		time.Sleep(time.Millisecond) // sleep a bit to avoid busy-loop; sleeping 1ms is sufficient
		ts = NowMS() - s.epoch
	}
	return ts
}

// Decompose breaks an ID into its components (timestamp, nodeID, sequence).
func (s *Snowflake) Decompose(id uint64) (timestamp int64, nodeID int64, sequence int64) {
	// reconstruct using stored shifts and masks
	sequenceMask := int64(s.maxSequence)
	nodeMask := int64(s.maxNode)

	sequence = int64(id & uint64(sequenceMask))
	nodeID = int64((id >> s.nodeShift) & uint64(nodeMask))
	timestamp = int64(id >> s.timeShift)

	// convert timestamp back to unix ms
	timestamp = timestamp + s.epoch
	return
}
