package calls

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// activeCall is a call that rings or runs.
type activeCall struct {
	id             uuid.UUID
	conversationID uuid.UUID
	callerID       uuid.UUID
	calleeID       uuid.UUID
	answered       bool
	ringTimer      *time.Timer
}

// isParticipant reports whether userID is the caller or the callee.
func (c *activeCall) isParticipant(userID uuid.UUID) bool {
	return c.callerID == userID || c.calleeID == userID
}

// otherParticipant returns the participant who isn't userID.
func (c *activeCall) otherParticipant(userID uuid.UUID) uuid.UUID {
	if c.callerID == userID {
		return c.calleeID
	}

	return c.callerID
}

// callStore holds the calls that ring or run, in this process's memory: calls
// are not stored, and a call between users connected to different replicas
// can't be signalled. Every method is one atomic step, so two frames racing
// for the same call (an answer and the ring timeout, say) can't both win.
type callStore struct {
	mu             sync.Mutex
	byID           map[uuid.UUID]*activeCall
	byConversation map[uuid.UUID]uuid.UUID
	byUser         map[uuid.UUID]map[uuid.UUID]struct{}
}

func newCallStore() *callStore {
	return &callStore{
		mu:             sync.Mutex{},
		byID:           make(map[uuid.UUID]*activeCall),
		byConversation: make(map[uuid.UUID]uuid.UUID),
		byUser:         make(map[uuid.UUID]map[uuid.UUID]struct{}),
	}
}

// add registers the call unless its id is taken or its conversation already
// has a call; ringTimeout ends it unless it was answered by then.
func (s *callStore) add(call *activeCall, ringTimeout time.Duration, onTimeout func(callID uuid.UUID)) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, taken := s.byID[call.id]; taken {
		return false
	}

	if _, busy := s.byConversation[call.conversationID]; busy {
		return false
	}

	call.ringTimer = time.AfterFunc(ringTimeout, func() { onTimeout(call.id) })
	s.byID[call.id] = call
	s.byConversation[call.conversationID] = call.id

	for _, userID := range []uuid.UUID{call.callerID, call.calleeID} {
		if s.byUser[userID] == nil {
			s.byUser[userID] = make(map[uuid.UUID]struct{})
		}

		s.byUser[userID][call.id] = struct{}{}
	}

	return true
}

// get returns a copy of the call, if it rings or runs.
func (s *callStore) get(callID uuid.UUID) (activeCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, ok := s.byID[callID]
	if !ok {
		return activeCall{}, false
	}

	return *call, true
}

// answer marks a ringing call answered by calleeID and stops its ring timer.
// It returns the call and whether this answer took effect.
func (s *callStore) answer(callID, calleeID uuid.UUID) (activeCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, ok := s.byID[callID]
	if !ok || call.calleeID != calleeID || call.answered {
		return activeCall{}, false
	}

	call.answered = true
	call.ringTimer.Stop()

	return *call, true
}

// remove ends the call and returns it, if it still rang or ran and userID
// takes part in it; with onlyRinging, only while it still rings.
func (s *callStore) remove(callID, userID uuid.UUID, onlyRinging bool) (activeCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	call, ok := s.byID[callID]
	if !ok || (userID != uuid.Nil && !call.isParticipant(userID)) || (onlyRinging && call.answered) {
		return activeCall{}, false
	}

	call.ringTimer.Stop()
	delete(s.byID, callID)
	delete(s.byConversation, call.conversationID)

	for _, participantID := range []uuid.UUID{call.callerID, call.calleeID} {
		delete(s.byUser[participantID], callID)

		if len(s.byUser[participantID]) == 0 {
			delete(s.byUser, participantID)
		}
	}

	return *call, true
}

// callsOf returns the ids of the calls userID takes part in.
func (s *callStore) callsOf(userID uuid.UUID) []uuid.UUID {
	s.mu.Lock()
	defer s.mu.Unlock()

	ids := make([]uuid.UUID, 0, len(s.byUser[userID]))
	for callID := range s.byUser[userID] {
		ids = append(ids, callID)
	}

	return ids
}

// stopAll stops every ring timer, for shutdown.
func (s *callStore) stopAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, call := range s.byID {
		call.ringTimer.Stop()
	}
}
