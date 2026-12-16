package calls

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

const ringTimeout = 25 * time.Second

type activeCall struct {
	id             uuid.UUID
	conversationID uuid.UUID
	callerID       uuid.UUID
	calleeID       uuid.UUID
	sdpOffer       string
	audioOnly      bool
	isActive       bool
	createdAt      time.Time
	ringTimer      *time.Timer
}

func (a *activeCall) otherParticipant(userID uuid.UUID) uuid.UUID {
	if a.callerID == userID {
		return a.calleeID
	}
	return a.callerID
}

// callStateStore holds in-memory active call state.
// It is the runtime source of truth; the DB is only for persistence.
type callStateStore struct {
	mu             sync.Mutex
	byCallID       map[uuid.UUID]*activeCall
	byConversation map[uuid.UUID]uuid.UUID // convID -> callID
	byUser         map[uuid.UUID]uuid.UUID // userID -> callID (both participants)
}

func newCallStateStore() *callStateStore {
	return &callStateStore{
		byCallID:       make(map[uuid.UUID]*activeCall),
		byConversation: make(map[uuid.UUID]uuid.UUID),
		byUser:         make(map[uuid.UUID]uuid.UUID),
	}
}

// add registers a new call. Both participants are indexed in byUser immediately
// so disconnect detection works even before the callee answers.
func (s *callStateStore) add(call *activeCall) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byCallID[call.id] = call
	s.byConversation[call.conversationID] = call.id
	s.byUser[call.callerID] = call.id
	s.byUser[call.calleeID] = call.id
}

func (s *callStateStore) getByCallID(id uuid.UUID) (*activeCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	call, ok := s.byCallID[id]
	return call, ok
}

func (s *callStateStore) getByConversation(convID uuid.UUID) (*activeCall, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	callID, ok := s.byConversation[convID]
	if !ok {
		return nil, false
	}
	call, ok := s.byCallID[callID]
	return call, ok
}

func (s *callStateStore) getUserCall(userID uuid.UUID) (uuid.UUID, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	callID, ok := s.byUser[userID]
	return callID, ok
}

// markActive stops the ring timer and transitions the call to active state.
func (s *callStateStore) markActive(callID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	call, ok := s.byCallID[callID]
	if !ok {
		return
	}
	if call.ringTimer != nil {
		call.ringTimer.Stop()
		call.ringTimer = nil
	}
	call.isActive = true
}

// remove deletes the call from all indexes and stops any pending ring timer.
// Idempotent: safe to call if the call no longer exists.
func (s *callStateStore) remove(callID uuid.UUID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	call, ok := s.byCallID[callID]
	if !ok {
		return
	}
	if call.ringTimer != nil {
		call.ringTimer.Stop()
		call.ringTimer = nil
	}
	delete(s.byCallID, callID)
	delete(s.byConversation, call.conversationID)
	delete(s.byUser, call.callerID)
	delete(s.byUser, call.calleeID)
}
