import React from 'react';
import { Text, TextInput, type TextInputProps, View } from 'react-native';

import { ParklyTheme } from '@/constants/theme';

interface AuthInputProps extends TextInputProps {
  label: string;
  error?: string;
}

export function AuthInput({ label, error, style, ...rest }: AuthInputProps) {
  return (
    <View className="mb-4">
      <Text className="mb-1.5 text-[13px] font-medium text-parkly-text-secondary">{label}</Text>
      <TextInput
        className={`rounded-parkly border bg-parkly-input-bg px-[14px] py-3 text-[15px] text-white ${error ? 'border-parkly-error' : 'border-parkly-input-border'}`}
        style={style}
        placeholderTextColor={ParklyTheme.textMuted}
        {...rest}
      />
      {!!error && <Text className="mt-1 text-xs text-parkly-error">{error}</Text>}
    </View>
  );
}
