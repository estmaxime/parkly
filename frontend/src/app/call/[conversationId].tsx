import { MaterialCommunityIcons } from '@expo/vector-icons';
import { useFocusEffect } from '@react-navigation/native';
import { Stack, useLocalSearchParams, useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { Pressable, Text, View } from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';

import { RtcVideoView } from '@/components/call/rtc-video-view';
import { ChatAvatar } from '@/components/chat/chat-avatar';
import { ScreenErrorState } from '@/components/ui/screen-error-state';
import { MOCK_USER } from '@/services/auth/constants';
import { getCallService, type VoiceCallSession, type VoiceCallSnapshot } from '@/services/calls';
import { type ChatThread, getChatRepository } from '@/services/chat';
import { useAppSelector } from '@/store/hooks';
import { normalizeError } from '@/utils/error';

const FINAL_STATE_EXIT_DELAY_MS = 1500;

function isTerminalCall(session: VoiceCallSession | null) {
  return !session || session.status === 'ended' || session.status === 'failed';
}

function formatDuration(startedAt?: string, endedAt?: string) {
  if (!startedAt) {
    return '00:00';
  }

  const start = new Date(startedAt).getTime();
  const end = endedAt ? new Date(endedAt).getTime() : Date.now();
  const totalSeconds = Math.max(0, Math.floor((end - start) / 1000));
  const minutes = Math.floor(totalSeconds / 60)
    .toString()
    .padStart(2, '0');
  const seconds = (totalSeconds % 60).toString().padStart(2, '0');

  return `${minutes}:${seconds}`;
}

function getStatusTitle(session: VoiceCallSession | null) {
  if (!session) {
    return 'Preparing call...';
  }

  if (session.direction === 'incoming' && session.status === 'ringing') {
    return 'Incoming call';
  }

  switch (session.status) {
    case 'dialing':
      return 'Calling...';
    case 'ringing':
      return 'Ringing...';
    case 'connecting':
      return 'Connecting...';
    case 'connected':
      return 'On call';
    case 'ended':
      return 'Call ended';
    case 'failed':
      return 'Call failed';
    case 'preflight_blocked':
      return 'Calling unavailable';
    default:
      return 'Preparing call...';
  }
}

function getStatusDetail(
  session: VoiceCallSession | null,
  signalingState: VoiceCallSnapshot['signalingState'],
  fallbackName: string,
  elapsedLabel: string,
  errorMessage: string | null,
) {
  if (errorMessage) {
    return errorMessage;
  }

  if (!session) {
    return `Setting up a call with ${fallbackName}`;
  }

  switch (session.status) {
    case 'dialing':
      return `Connecting to ${session.participantName}`;
    case 'ringing':
      return session.direction === 'incoming'
        ? `${session.participantName} is calling you`
        : `${session.participantName}'s device is ringing`;
    case 'connecting':
      return `Signaling ${signalingState}. Negotiating audio`;
    case 'connected':
      return elapsedLabel;
    case 'ended':
      return session.reason ? `Reason: ${session.reason}` : 'Closing call screen...';
    case 'failed':
      return session.errorMessage ?? 'Closing call screen...';
    case 'preflight_blocked':
      return 'This runtime cannot place calls.';
    default:
      return `Signaling ${signalingState}`;
  }
}

function ActionButton({
  accessibilityLabel,
  backgroundColor,
  color,
  disabled,
  icon,
  onPress,
  testID,
}: {
  accessibilityLabel: string;
  backgroundColor: string;
  color: string;
  disabled?: boolean;
  icon: React.ComponentProps<typeof MaterialCommunityIcons>['name'];
  onPress: () => void;
  testID: string;
}) {
  return (
    <Pressable
      onPress={onPress}
      disabled={disabled}
      accessibilityLabel={accessibilityLabel}
      accessibilityRole="button"
      testID={testID}
      className={`h-14 w-14 items-center justify-center rounded-full ${
        disabled ? 'opacity-50' : 'active:opacity-85'
      }`}
      style={{ backgroundColor }}
    >
      <MaterialCommunityIcons name={icon} size={24} color={color} />
    </Pressable>
  );
}

export default function VoiceCallScreen() {
  const router = useRouter();
  const params = useLocalSearchParams<{ conversationId?: string }>();
  const currentUserId = useAppSelector((state) => state.auth.user?.id) ?? MOCK_USER.id;
  const chatRepository = useMemo(() => getChatRepository(), []);
  const callService = useMemo(() => getCallService(), []);
  const [thread, setThread] = useState<ChatThread | null>(null);
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [callSnapshot, setCallSnapshot] = useState<VoiceCallSnapshot>(() =>
    callService.getSnapshot(),
  );
  const [elapsedLabel, setElapsedLabel] = useState('00:00');
  const attemptedConversationIdRef = useRef<string | null>(null);
  const exitTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const conversationId = typeof params.conversationId === 'string' ? params.conversationId : null;
  const session = callSnapshot.session;
  const isIncomingRinging = session?.direction === 'incoming' && session.status === 'ringing';
  const isConnected = session?.status === 'connected';
  const connectedSession = isConnected ? session : null;
  const isFinalState = !!session && (session.status === 'ended' || session.status === 'failed');
  const hasRemoteVideo = !!(
    session?.isRemoteVideoEnabled &&
    session.remoteStreamUrl &&
    !isFinalState
  );
  const hasLocalVideo = !!(session?.isLocalVideoEnabled && session.localStreamUrl && !isFinalState);

  const loadThread = useCallback(async () => {
    if (!conversationId) {
      setThread(null);
      return;
    }

    try {
      setErrorMessage(null);
      const nextThread = await chatRepository.getThread(conversationId);
      setThread(nextThread);
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
      setThread(null);
    }
  }, [chatRepository, conversationId]);

  const navigateBack = useCallback(() => {
    if (router.canGoBack()) {
      router.back();
      return;
    }

    if (conversationId) {
      router.replace({
        params: { conversationId },
        pathname: '/chat/[conversationId]',
      });
    }
  }, [conversationId, router]);

  useFocusEffect(
    useCallback(() => {
      void loadThread();

      const unsubscribeChat = chatRepository.subscribe((event) => {
        if (
          event.type === 'connection_changed' ||
          !conversationId ||
          !event.conversationId ||
          event.conversationId === conversationId
        ) {
          void loadThread();
        }
      });

      const unsubscribeCall = callService.subscribe((snapshot) => {
        setCallSnapshot(snapshot);
      });

      return () => {
        unsubscribeChat();
        unsubscribeCall();
      };
    }, [callService, chatRepository, conversationId, loadThread]),
  );

  useEffect(() => {
    if (!conversationId || !thread || thread.participant.id === currentUserId) {
      return;
    }

    if (session && !isTerminalCall(session) && session.conversationId === conversationId) {
      return;
    }

    if (attemptedConversationIdRef.current === conversationId) {
      return;
    }

    attemptedConversationIdRef.current = conversationId;

    void callService
      .startOutgoingCall({
        conversationId,
        participantId: thread.participant.id,
        participantName: thread.participant.shortName,
      })
      .catch((error) => {
        setErrorMessage(normalizeError(error).message);
      });
  }, [callService, conversationId, currentUserId, session, thread]);

  useEffect(() => {
    if (!isConnected) {
      setElapsedLabel(formatDuration(session?.startedAt, session?.endedAt));
      return;
    }

    const updateElapsedLabel = () => {
      setElapsedLabel(formatDuration(session.startedAt, session.endedAt));
    };

    updateElapsedLabel();
    const intervalId = setInterval(updateElapsedLabel, 1000);

    return () => {
      clearInterval(intervalId);
    };
  }, [isConnected, session?.endedAt, session?.startedAt]);

  useEffect(() => {
    if (!isFinalState) {
      return;
    }

    const exitTimer = setTimeout(() => {
      exitTimerRef.current = null;
      navigateBack();
    }, FINAL_STATE_EXIT_DELAY_MS);
    exitTimerRef.current = exitTimer;

    return () => {
      clearTimeout(exitTimer);
      exitTimerRef.current = null;
    };
  }, [isFinalState, navigateBack]);

  const handleBack = useCallback(async () => {
    if (session && !isTerminalCall(session)) {
      try {
        await callService.hangUp();
      } catch (error) {
        setErrorMessage(normalizeError(error).message);
        return;
      }
    }

    navigateBack();
  }, [callService, navigateBack, session]);

  const handleAcceptIncomingCall = useCallback(async () => {
    try {
      setErrorMessage(null);
      await callService.acceptIncomingCall();
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    }
  }, [callService]);

  const handleRejectIncomingCall = useCallback(async () => {
    try {
      setErrorMessage(null);
      await callService.rejectIncomingCall();
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    } finally {
      navigateBack();
    }
  }, [callService, navigateBack]);

  const handleHangUp = useCallback(async () => {
    try {
      setErrorMessage(null);
      await callService.hangUp();
    } catch (error) {
      setErrorMessage(normalizeError(error).message);
    }
  }, [callService]);

  const handleToggleVideo = useCallback(
    async (activeSession: VoiceCallSession) => {
      try {
        setErrorMessage(null);
        await callService.setVideoEnabled(!activeSession.isLocalVideoEnabled);
      } catch (error) {
        setErrorMessage(normalizeError(error).message);
      }
    },
    [callService],
  );

  const handleSwitchCamera = useCallback(() => {
    callService.switchCamera();
  }, [callService]);

  const participantName = session?.participantName ?? thread?.participant.shortName ?? 'Call';
  const avatarInitials = thread?.participant.initials ?? participantName.slice(0, 2).toUpperCase();
  const avatarColor = thread?.participant.avatarColor ?? '#F3C5B1';
  const statusTitle = getStatusTitle(session);
  const statusDetail = getStatusDetail(
    session,
    callSnapshot.signalingState,
    participantName,
    elapsedLabel,
    errorMessage,
  );

  return (
    <SafeAreaView
      testID="call-screen"
      className={`flex-1 ${hasRemoteVideo ? 'bg-black' : 'bg-parkly-bg'}`}
      edges={['top']}
    >
      <Stack.Screen options={{ headerShown: false }} />
      <StatusBar style="light" />

      {hasRemoteVideo ? (
        <RtcVideoView
          streamUrl={session?.remoteStreamUrl}
          objectFit="cover"
          testID="call-remote-video"
          style={{
            bottom: 0,
            left: 0,
            position: 'absolute',
            right: 0,
            top: 0,
          }}
        />
      ) : null}

      <View className="flex-1 px-4 pb-8 pt-4">
        <View className="flex-row items-center justify-between">
          <Pressable
            onPress={() => {
              void handleBack();
            }}
            testID="call-back-button"
            className={`h-10 w-10 items-center justify-center rounded-full active:opacity-85 ${
              hasRemoteVideo ? 'bg-black/45' : 'bg-parkly-surface'
            }`}
          >
            <MaterialCommunityIcons name="chevron-left" size={28} color="#ffffff" />
          </Pressable>

          <Text
            testID="call-screen-title"
            className="text-[18px] font-bold leading-6 text-parkly-text-primary"
          >
            Call
          </Text>

          <View className="h-10 w-10" />
        </View>

        <View className="flex-1">
          {thread ? (
            <View className="relative flex-1">
              {hasRemoteVideo ? (
                <View className="flex-1 items-center justify-end pb-8">
                  <View className="items-center gap-2 rounded-lg bg-black/45 px-4 py-3">
                    <Text className="text-[14px] font-semibold leading-5 text-[#38FF14]">
                      {statusTitle}
                    </Text>
                    {errorMessage ? (
                      <Text className="max-w-[260px] text-center text-[13px] leading-5 text-[#ff8b8b]">
                        {errorMessage}
                      </Text>
                    ) : (
                      <Text className="text-[20px] font-bold tracking-[2px] text-parkly-text-primary">
                        {elapsedLabel}
                      </Text>
                    )}
                  </View>
                </View>
              ) : (
                <View className="flex-1 items-center justify-center">
                  <View className="w-full items-center gap-6">
                    <View className="h-[120px] w-[120px] items-center justify-center rounded-full border border-white/10 bg-parkly-surface">
                      <ChatAvatar
                        backgroundColor={avatarColor}
                        initials={avatarInitials}
                        size={96}
                      />
                    </View>

                    <View className="items-center gap-2">
                      <Text className="text-[32px] font-bold leading-9 text-parkly-text-primary">
                        {participantName}
                      </Text>
                      <View
                        className={`rounded-full px-4 py-2 ${
                          isFinalState
                            ? session?.status === 'failed'
                              ? 'bg-[#4d1717]'
                              : 'bg-parkly-surface'
                            : isConnected
                              ? 'bg-[#153c12]'
                              : 'bg-parkly-surface'
                        }`}
                      >
                        <Text
                          className={`text-[14px] font-semibold leading-5 ${
                            isFinalState
                              ? session?.status === 'failed'
                                ? 'text-[#ff8b8b]'
                                : 'text-parkly-text-primary'
                              : isConnected
                                ? 'text-[#38FF14]'
                                : 'text-parkly-text-primary'
                          }`}
                        >
                          {statusTitle}
                        </Text>
                      </View>
                      <Text className="max-w-[290px] text-center text-[15px] leading-6 text-parkly-text-secondary">
                        {statusDetail}
                      </Text>
                      {isConnected ? (
                        <Text className="pt-2 text-[22px] font-bold tracking-[2px] text-parkly-text-primary">
                          {elapsedLabel}
                        </Text>
                      ) : null}
                    </View>
                  </View>
                </View>
              )}

              {hasLocalVideo ? (
                <View className="absolute right-0 top-5 h-36 w-24 overflow-hidden rounded-lg border border-white/20 bg-black">
                  <RtcVideoView
                    mirror={session?.cameraFacing === 'front'}
                    objectFit="cover"
                    streamUrl={session?.localStreamUrl}
                    testID="call-local-video"
                    zOrder={1}
                    style={{ height: '100%', width: '100%' }}
                  />
                </View>
              ) : null}
            </View>
          ) : (
            <ScreenErrorState
              testID="call-unavailable-state"
              title="Call setup unavailable"
              message={errorMessage ?? 'The selected conversation could not be loaded.'}
              actionLabel={conversationId ? 'Try again' : undefined}
              actionTestID="call-retry-button"
              backgroundColor="#112118"
              onAction={conversationId ? () => void loadThread() : undefined}
              secondaryActionLabel="Go back"
              secondaryActionTestID="call-back-button"
              onSecondaryAction={navigateBack}
            />
          )}
        </View>

        {thread ? (
          <View className="pb-1 pt-6">
            {isIncomingRinging ? (
              <View className="flex-row items-center justify-center gap-10">
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel="Decline call"
                    backgroundColor="#db3b35"
                    color="#ffffff"
                    icon="phone-hangup"
                    onPress={() => {
                      void handleRejectIncomingCall();
                    }}
                    testID="call-decline-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">Decline</Text>
                </View>
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel="Answer call"
                    backgroundColor="#38FF14"
                    color="#052500"
                    icon="phone"
                    onPress={() => {
                      void handleAcceptIncomingCall();
                    }}
                    testID="call-accept-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">Answer</Text>
                </View>
              </View>
            ) : connectedSession ? (
              <View className="flex-row items-center justify-center gap-4">
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel={
                      connectedSession.isMuted ? 'Unmute microphone' : 'Mute microphone'
                    }
                    backgroundColor={connectedSession.isMuted ? '#38FF14' : '#172417'}
                    color={connectedSession.isMuted ? '#052500' : '#ffffff'}
                    icon={connectedSession.isMuted ? 'microphone' : 'microphone-off'}
                    onPress={() => {
                      callService.setMuted(!connectedSession.isMuted);
                    }}
                    testID="call-mute-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">
                    {connectedSession.isMuted ? 'Unmute' : 'Mute'}
                  </Text>
                </View>
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel={
                      connectedSession.isLocalVideoEnabled ? 'Turn camera off' : 'Turn camera on'
                    }
                    backgroundColor={connectedSession.isLocalVideoEnabled ? '#38FF14' : '#172417'}
                    color={connectedSession.isLocalVideoEnabled ? '#052500' : '#ffffff'}
                    disabled={connectedSession.isVideoNegotiating}
                    icon={connectedSession.isLocalVideoEnabled ? 'video' : 'video-off'}
                    onPress={() => {
                      void handleToggleVideo(connectedSession);
                    }}
                    testID="call-camera-toggle-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">
                    {connectedSession.isLocalVideoEnabled ? 'Video On' : 'Video'}
                  </Text>
                </View>
                {connectedSession.isLocalVideoEnabled ? (
                  <View className="items-center gap-3">
                    <ActionButton
                      accessibilityLabel="Switch camera"
                      backgroundColor="#172417"
                      color="#ffffff"
                      icon="camera-flip"
                      onPress={handleSwitchCamera}
                      testID="call-switch-camera-button"
                    />
                    <Text className="text-[13px] leading-5 text-parkly-text-secondary">Flip</Text>
                  </View>
                ) : null}
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel={
                      connectedSession.isSpeakerOn ? 'Turn speaker off' : 'Turn speaker on'
                    }
                    backgroundColor={connectedSession.isSpeakerOn ? '#38FF14' : '#172417'}
                    color={connectedSession.isSpeakerOn ? '#052500' : '#ffffff'}
                    icon="volume-high"
                    onPress={() => {
                      callService.setSpeakerOn(!connectedSession.isSpeakerOn);
                    }}
                    testID="call-speaker-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">
                    {connectedSession.isSpeakerOn ? 'Speaker On' : 'Speaker'}
                  </Text>
                </View>
                <View className="items-center gap-3">
                  <ActionButton
                    accessibilityLabel="Hang up"
                    backgroundColor="#db3b35"
                    color="#ffffff"
                    icon="phone-hangup"
                    onPress={() => {
                      void handleHangUp();
                    }}
                    testID="call-hangup-button"
                  />
                  <Text className="text-[13px] leading-5 text-parkly-text-secondary">Hang up</Text>
                </View>
              </View>
            ) : isFinalState ? (
              <View className="items-center gap-2">
                <Text className="text-[14px] leading-5 text-parkly-text-secondary">
                  Closing call screen...
                </Text>
              </View>
            ) : (
              <View className="items-center gap-3">
                <ActionButton
                  accessibilityLabel="Cancel call"
                  backgroundColor="#db3b35"
                  color="#ffffff"
                  icon="phone-hangup"
                  onPress={() => {
                    void handleHangUp();
                  }}
                  testID="call-cancel-button"
                />
                <Text className="text-[13px] leading-5 text-parkly-text-secondary">
                  Cancel call
                </Text>
              </View>
            )}
          </View>
        ) : null}

        {thread?.participant.id === currentUserId ? (
          <Text className="pt-3 text-center text-[12px] leading-4 text-parkly-text-secondary">
            Calling yourself is blocked by backend authorization.
          </Text>
        ) : null}
      </View>
    </SafeAreaView>
  );
}
