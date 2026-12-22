package calls

import (
	"time"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/chatting/internal/transport/http/oapi"
)

func incomingCallFrame(call activeCall, callerName, sdpOffer string, audioOnly bool, at time.Time) oapi.CallIncomingFrame {
	var frame oapi.CallIncomingFrame

	frame.Type = oapi.IncomingCall
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.CallerId = call.callerID
	frame.Data.CallerName = callerName
	frame.Data.SdpOffer = sdpOffer
	frame.Data.AudioOnly = audioOnly
	frame.Data.CreatedAt = at.UTC()

	return frame
}

func ringingFrame(call activeCall, at time.Time) oapi.CallRingingFrame {
	var frame oapi.CallRingingFrame

	frame.Type = oapi.CallRinging
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.CreatedAt = at.UTC()

	return frame
}

func answeredFrame(call activeCall, sdpAnswer string, at time.Time) oapi.CallAnsweredFrame {
	var frame oapi.CallAnsweredFrame

	frame.Type = oapi.CallAnswered
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.CalleeId = call.calleeID
	frame.Data.SdpAnswer = sdpAnswer
	frame.Data.AnsweredAt = at.UTC()

	return frame
}

func iceCandidateFrame(callID uuid.UUID, candidate oapi.IceCandidate) oapi.CallIceCandidateEventFrame {
	var frame oapi.CallIceCandidateEventFrame

	frame.Type = oapi.CallIceCandidateEventFrameTypeIceCandidate
	frame.Data.CallId = callID
	frame.Data.Candidate = candidate

	return frame
}

func renegotiateOfferFrame(
	call activeCall, senderID uuid.UUID, sdpOffer string, videoEnabled bool, at time.Time,
) oapi.CallRenegotiateOfferEventFrame {
	var frame oapi.CallRenegotiateOfferEventFrame

	frame.Type = oapi.CallRenegotiateOfferEventFrameTypeCallRenegotiateOffer
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.SenderId = senderID
	frame.Data.SdpOffer = sdpOffer
	frame.Data.VideoEnabled = videoEnabled
	frame.Data.CreatedAt = at.UTC()

	return frame
}

func renegotiateAnswerFrame(
	call activeCall, senderID uuid.UUID, sdpAnswer string, videoEnabled bool, at time.Time,
) oapi.CallRenegotiateAnswerEventFrame {
	var frame oapi.CallRenegotiateAnswerEventFrame

	frame.Type = oapi.CallRenegotiateAnswerEventFrameTypeCallRenegotiateAnswer
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.SenderId = senderID
	frame.Data.SdpAnswer = sdpAnswer
	frame.Data.VideoEnabled = videoEnabled
	frame.Data.AnsweredAt = at.UTC()

	return frame
}

func rejectedFrame(call activeCall, reason string, at time.Time) oapi.CallRejectedFrame {
	var frame oapi.CallRejectedFrame

	frame.Type = oapi.CallRejected
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.Reason = &reason
	frame.Data.RejectedAt = at.UTC()

	return frame
}

func endedFrame(call activeCall, reason string, at time.Time) oapi.CallEndedFrame {
	var frame oapi.CallEndedFrame

	frame.Type = oapi.CallEnded
	frame.Data.CallId = call.id
	frame.Data.ConversationId = call.conversationID
	frame.Data.Reason = reason
	frame.Data.EndedAt = at.UTC()

	return frame
}

func callErrorFrame(
	callID uuid.UUID, convID *uuid.UUID, code oapi.CallErrorFrameDataCode, message string,
) oapi.CallErrorFrame {
	var frame oapi.CallErrorFrame

	frame.Type = oapi.CallError
	frame.Data.CallId = callID
	frame.Data.ConversationId = convID
	frame.Data.Code = code
	frame.Data.Message = message

	return frame
}
