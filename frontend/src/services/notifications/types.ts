export interface ChatNotificationPayload {
  conversationId: string;
  messageId: string;
  senderId: string;
  senderName: string;
  content: string;
}

export type PushTokenPlatform = 'android' | 'ios';

export type ChatNotificationData = {
  type: 'chat_message';
  conversationId: string;
  messageId: string;
  senderId: string;
};

export type NotificationResponseLike = {
  notification: {
    request: {
      content: {
        data?: unknown;
      };
      identifier?: string;
    };
  };
};

export type NotificationSubscription = {
  remove: () => void;
};

export type NotificationsModule = {
  AndroidImportance: {
    HIGH: number;
  };
  AndroidNotificationVisibility: {
    PUBLIC: number;
  };
  addNotificationResponseReceivedListener: (
    listener: (response: NotificationResponseLike) => void,
  ) => NotificationSubscription;
  getExpoPushTokenAsync: (input: { projectId: string }) => Promise<{ data: string }>;
  getLastNotificationResponseAsync: () => Promise<NotificationResponseLike | null>;
  getPermissionsAsync: () => Promise<{ status: string }>;
  requestPermissionsAsync: (input: {
    ios?: {
      allowAlert?: boolean;
      allowBadge?: boolean;
      allowSound?: boolean;
    };
  }) => Promise<{ status: string }>;
  scheduleNotificationAsync: (input: {
    content: {
      body: string;
      data: ChatNotificationData;
      sound: string;
      title: string;
    };
    trigger: null;
  }) => Promise<string>;
  setNotificationChannelAsync: (
    channelId: string,
    input: {
      description: string;
      importance: number;
      lockscreenVisibility: number;
      name: string;
      sound: string;
      vibrationPattern: number[];
    },
  ) => Promise<void>;
  setNotificationHandler: (handler: {
    handleNotification: () => Promise<{
      shouldPlaySound: boolean;
      shouldSetBadge: boolean;
      shouldShowBanner: boolean;
      shouldShowList: boolean;
    }>;
  }) => void;
};
