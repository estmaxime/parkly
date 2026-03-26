import { AntDesign, Feather } from '@expo/vector-icons';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  ActivityIndicator,
  Alert,
  KeyboardAvoidingView,
  Platform,
  ScrollView,
  Text,
  TextInput,
  TouchableOpacity,
  View,
} from 'react-native';
import { SafeAreaView } from 'react-native-safe-area-context';
import { z } from 'zod';

import { ParklyTheme } from '@/constants/theme';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { clearError, signIn } from '@/store/slices/auth-slice';

const loginSchema = z.object({
  email: z.string().email('Enter a valid email address'),
  password: z.string().min(6, 'Password must be at least 6 characters'),
});

type LoginFormValues = z.infer<typeof loginSchema>;

function handleUnavailable(): void {
  Alert.alert('Not available yet', 'This feature is coming soon.');
}

export default function LoginScreen() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { status, error: authError } = useAppSelector((s) => s.auth);
  const isLoading = status === 'loading';
  const [showPassword, setShowPassword] = useState(false);

  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  });

  const onSubmit = async (values: LoginFormValues): Promise<void> => {
    dispatch(clearError());
    await dispatch(signIn(values));
  };

  return (
    <SafeAreaView testID="auth-login-screen" className="flex-1 bg-parkly-bg">
      <StatusBar style="light" />

      {/* Background decorative orbs */}
      <View className="absolute inset-0" pointerEvents="none">
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{ right: -132, top: -176, width: 600, height: 600, borderRadius: 300 }}
        />
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.05]"
          style={{ left: -39, top: 353, width: 300, height: 300, borderRadius: 150 }}
        />
      </View>

      <KeyboardAvoidingView
        behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
        className="flex-1"
      >
        <ScrollView
          contentContainerStyle={{
            flexGrow: 1,
            paddingHorizontal: 24,
            paddingBottom: 32,
            justifyContent: 'center',
          }}
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
        >
          {/* Logo */}
          <View className="mb-6 mt-6 items-center">
            <View
              className="h-16 w-16 items-center justify-center rounded-2xl bg-parkly-accent"
              style={{
                shadowColor: '#38FF14',
                shadowOffset: { width: 0, height: 10 },
                shadowOpacity: 0.4,
                shadowRadius: 15,
                elevation: 10,
              }}
            >
              <Text className="text-[32px] font-bold text-parkly-accent-text">P</Text>
            </View>
          </View>

          {/* Welcome */}
          <View className="mb-8 items-center">
            <Text
              className="mb-2 text-[30px] font-extrabold text-white"
              style={{ letterSpacing: -0.75 }}
            >
              Welcome back
            </Text>
            <Text className="text-center text-sm text-parkly-text-secondary">
              Find your spot or rent your space.
            </Text>
          </View>

          {/* Form */}
          <View className="mb-6">
            {/* Email */}
            <View className="mb-5">
              <Text className="mb-2 text-xs font-semibold text-parkly-text-secondary">
                Email address
              </Text>
              <Controller
                control={control}
                name="email"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-[58px] flex-row items-center rounded-parkly border bg-parkly-input-bg pl-3 pr-[14px] ${errors.email ? 'border-parkly-error' : 'border-parkly-input-border'}`}
                  >
                    <View className="mr-[10px] w-6 items-center">
                      <Feather name="mail" size={16} color={ParklyTheme.textSecondary} />
                    </View>
                    <TextInput
                      testID="auth-email-input"
                      className="h-full flex-1 text-base text-white"
                      placeholder="name@example.com"
                      placeholderTextColor="#5a6a5c"
                      value={value}
                      onChangeText={onChange}
                      onBlur={onBlur}
                      keyboardType="email-address"
                      autoCapitalize="none"
                      autoCorrect={false}
                      autoComplete="email"
                    />
                  </View>
                )}
              />
              {!!errors.email && (
                <Text className="mt-1 text-xs text-parkly-error">{errors.email.message}</Text>
              )}
            </View>

            {/* Password */}
            <View className="mb-5">
              <Text className="mb-2 text-xs font-semibold text-parkly-text-secondary">
                Password
              </Text>
              <Controller
                control={control}
                name="password"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-[58px] flex-row items-center rounded-parkly border bg-parkly-input-bg pl-3 pr-[14px] ${errors.password ? 'border-parkly-error' : 'border-parkly-input-border'}`}
                  >
                    <View className="mr-[10px] w-6 items-center">
                      <Feather name="lock" size={16} color={ParklyTheme.textSecondary} />
                    </View>
                    <TextInput
                      testID="auth-password-input"
                      className="h-full flex-1 text-base text-white"
                      placeholder="••••••••"
                      placeholderTextColor="#5a6a5c"
                      value={value}
                      onChangeText={onChange}
                      onBlur={onBlur}
                      secureTextEntry={!showPassword}
                      autoComplete="current-password"
                    />
                    <TouchableOpacity
                      onPress={() => setShowPassword((v) => !v)}
                      className="ml-1 p-[6px]"
                    >
                      <Feather
                        name={showPassword ? 'eye' : 'eye-off'}
                        size={18}
                        color={ParklyTheme.textSecondary}
                      />
                    </TouchableOpacity>
                  </View>
                )}
              />
              {!!errors.password && (
                <Text className="mt-1 text-xs text-parkly-error">{errors.password.message}</Text>
              )}
            </View>

            {!!authError && (
              <Text
                testID="auth-error-message"
                className="mb-4 text-center text-[13px] text-parkly-error"
              >
                {authError}
              </Text>
            )}

            <TouchableOpacity
              testID="auth-submit-button"
              className={`mt-2 h-[58px] items-center justify-center rounded-parkly bg-parkly-accent${isLoading ? ' opacity-60' : ''}`}
              style={{
                shadowColor: '#38FF14',
                shadowOffset: { width: 0, height: 0 },
                shadowOpacity: 0.3,
                shadowRadius: 20,
                elevation: 8,
              }}
              onPress={handleSubmit(onSubmit)}
              disabled={isLoading}
              activeOpacity={0.85}
            >
              {isLoading ? (
                <ActivityIndicator color="#0a0f0a" />
              ) : (
                <Text
                  className="text-[18px] font-bold text-parkly-accent-text"
                  style={{ letterSpacing: 0.3 }}
                >
                  Log In →
                </Text>
              )}
            </TouchableOpacity>
          </View>

          {/* Divider */}
          <View className="mb-6 flex-row items-center">
            <View className="h-px flex-1 bg-parkly-surface-border" />
            <Text
              className="mx-4 text-xs font-medium uppercase text-parkly-text-secondary"
              style={{ letterSpacing: 1.2 }}
            >
              OR
            </Text>
            <View className="h-px flex-1 bg-parkly-surface-border" />
          </View>

          {/* Google */}
          <TouchableOpacity
            className="mb-8 h-[58px] flex-row items-center justify-center gap-3 rounded-parkly bg-white"
            activeOpacity={0.8}
            onPress={handleUnavailable}
          >
            <AntDesign name="google" size={20} color="#EA4335" />
            <Text className="text-base font-bold text-[#0a0f0a]">Continue with Google</Text>
          </TouchableOpacity>

          {/* Footer */}
          <View className="flex-row items-center justify-center">
            <Text className="text-sm text-parkly-text-secondary">New to Parkly? </Text>
            <TouchableOpacity testID="auth-sign-up" onPress={() => router.push('/(auth)/register')}>
              <Text className="text-sm font-bold text-parkly-accent">Sign up</Text>
            </TouchableOpacity>
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
