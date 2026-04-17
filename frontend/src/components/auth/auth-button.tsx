import React from 'react';
import {
  ActivityIndicator,
  Text,
  TouchableOpacity,
  type TouchableOpacityProps,
} from 'react-native';

interface AuthButtonProps extends TouchableOpacityProps {
  label: string;
  loading?: boolean;
}

export function AuthButton({ label, loading = false, style, disabled, ...rest }: AuthButtonProps) {
  const isDisabled = disabled || loading;

  return (
    <TouchableOpacity
      className={`items-center bg-parkly-accent rounded-parkly py-[14px]${isDisabled ? ' opacity-60' : ''}`}
      style={style}
      disabled={isDisabled}
      activeOpacity={0.8}
      {...rest}
    >
      {loading ? (
        <ActivityIndicator color="#ffffff" />
      ) : (
        <Text className="text-[15px] font-semibold text-white">{label}</Text>
      )}
    </TouchableOpacity>
  );
}
