import { AntDesign, Feather, MaterialCommunityIcons } from '@expo/vector-icons';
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
import { clearError, signUp } from '@/store/slices/auth-slice';

const registerSchema = z
  .object({
    fullName: z.string().trim().min(2, 'Full name must be at least 2 characters'),
    email: z.string().email('Enter a valid email address'),
    password: z.string().min(8, 'Password must be at least 8 characters'),
    confirmPassword: z.string().min(8, 'Password must be at least 8 characters'),
  })
  .refine((values) => values.password === values.confirmPassword, {
    path: ['confirmPassword'],
    message: 'Passwords do not match',
  });

type RegisterFormValues = z.infer<typeof registerSchema>;

function splitFullName(value: string): { firstName: string; lastName: string } {
  const normalized = value.trim().replace(/\s+/g, ' ');
  const separatorIndex = normalized.indexOf(' ');

  if (separatorIndex === -1) {
    return { firstName: normalized, lastName: '' };
  }

  return {
    firstName: normalized.slice(0, separatorIndex),
    lastName: normalized.slice(separatorIndex + 1),
  };
}

function handleUnavailable(): void {
  Alert.alert('Not available yet', 'Registration is not connected yet.');
}

export default function RegisterScreen() {
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { status, error: authError } = useAppSelector((state) => state.auth);
  const isLoading = status === 'loading';
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);

  const {
    control,
    handleSubmit,
    formState: { errors },
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      fullName: '',
      email: '',
      password: '',
      confirmPassword: '',
    },
  });

  const onSubmit = async (values: RegisterFormValues): Promise<void> => {
    const { firstName, lastName } = splitFullName(values.fullName);
    dispatch(clearError());
    await dispatch(
      signUp({
        firstname: firstName,
        lastname: lastName,
        email: values.email,
        password: values.password,
      }),
    );
  };

  return (
    <SafeAreaView testID="auth-register-screen" className="flex-1 bg-parkly-bg">
      <StatusBar style="light" />

      <View className="absolute inset-0" pointerEvents="none">
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{ right: -128, top: -128, width: 256, height: 256, borderRadius: 128 }}
        />
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{ left: -48, bottom: -96, width: 192, height: 192, borderRadius: 96 }}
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
            paddingTop: 24,
            paddingBottom: 32,
          }}
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
        >
          <Text
            className="text-[32px] font-extrabold text-white"
            style={{ letterSpacing: -0.6, lineHeight: 40 }}
          >
            Create account
          </Text>

          <View
            className="mt-6 rounded-parkly border border-parkly-surface-border bg-parkly-surface px-[25px] py-[24px]"
            style={{
              shadowColor: '#000000',
              shadowOffset: { width: 0, height: 8 },
              shadowOpacity: 0.2,
              shadowRadius: 16,
              elevation: 10,
            }}
          >
            <View className="mb-5">
              <Text className="mb-2 text-[14px] font-medium text-parkly-text-secondary">
                Full Name
              </Text>
              <Controller
                control={control}
                name="fullName"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-12 flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.fullName ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                  >
                    <Feather name="user" size={16} color={ParklyTheme.textSecondary} />
                    <TextInput
                      testID="auth-register-full-name-input"
                      className="ml-3 h-full flex-1 text-[14px] font-medium text-white"
                      value={value}
                      onBlur={onBlur}
                      onChangeText={onChange}
                      placeholder="Enter your full name"
                      placeholderTextColor={ParklyTheme.textSecondary}
                      autoCapitalize="words"
                    />
                  </View>
                )}
              />
              {!!errors.fullName && (
                <Text className="mt-1 text-xs text-parkly-error">{errors.fullName.message}</Text>
              )}
            </View>

            <View className="mb-5">
              <Text className="mb-2 text-[14px] font-medium text-parkly-text-secondary">
                Email Address
              </Text>
              <Controller
                control={control}
                name="email"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-12 flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.email ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                  >
                    <Feather name="mail" size={16} color={ParklyTheme.textSecondary} />
                    <TextInput
                      testID="auth-register-email-input"
                      className="ml-3 h-full flex-1 text-[14px] font-medium text-white"
                      value={value}
                      onBlur={onBlur}
                      onChangeText={onChange}
                      placeholder="name@example.com"
                      placeholderTextColor={ParklyTheme.textSecondary}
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

            <View className="mb-5">
              <Text className="mb-2 text-[14px] font-medium text-parkly-text-secondary">
                Password
              </Text>
              <Controller
                control={control}
                name="password"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-12 flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.password ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                  >
                    <Feather name="lock" size={16} color={ParklyTheme.textSecondary} />
                    <TextInput
                      testID="auth-register-password-input"
                      className="ml-3 h-full flex-1 text-[14px] font-medium text-white"
                      value={value}
                      onBlur={onBlur}
                      onChangeText={onChange}
                      placeholder="Create a password"
                      placeholderTextColor={ParklyTheme.textSecondary}
                      autoCapitalize="none"
                      secureTextEntry={!showPassword}
                      autoComplete="new-password"
                    />
                    <TouchableOpacity
                      accessibilityRole="button"
                      className="ml-2 p-1"
                      onPress={() => setShowPassword((prev) => !prev)}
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

            <View className="mb-5">
              <Text className="mb-2 text-[14px] font-medium text-parkly-text-secondary">
                Confirm Password
              </Text>
              <Controller
                control={control}
                name="confirmPassword"
                render={({ field: { onChange, onBlur, value } }) => (
                  <View
                    className={`h-12 flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.confirmPassword ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                  >
                    <MaterialCommunityIcons
                      name="lock-check-outline"
                      size={18}
                      color={ParklyTheme.textSecondary}
                    />
                    <TextInput
                      testID="auth-register-confirm-password-input"
                      className="ml-3 h-full flex-1 text-[14px] font-medium text-white"
                      value={value}
                      onBlur={onBlur}
                      onChangeText={onChange}
                      placeholder="Confirm your password"
                      placeholderTextColor={ParklyTheme.textSecondary}
                      autoCapitalize="none"
                      secureTextEntry={!showConfirmPassword}
                      autoComplete="new-password"
                    />
                    <TouchableOpacity
                      accessibilityRole="button"
                      className="ml-2 p-1"
                      onPress={() => setShowConfirmPassword((prev) => !prev)}
                    >
                      <Feather
                        name={showConfirmPassword ? 'eye' : 'eye-off'}
                        size={18}
                        color={ParklyTheme.textSecondary}
                      />
                    </TouchableOpacity>
                  </View>
                )}
              />
              {!!errors.confirmPassword && (
                <Text className="mt-1 text-xs text-parkly-error">
                  {errors.confirmPassword.message}
                </Text>
              )}
            </View>

            <TouchableOpacity
              testID="auth-register-submit-button"
              className={`h-12 items-center justify-center rounded-lg bg-parkly-accent${isLoading ? ' opacity-60' : ''}`}
              activeOpacity={0.85}
              onPress={handleSubmit(onSubmit)}
              disabled={isLoading}
              style={{
                shadowColor: '#19E66F',
                shadowOffset: { width: 0, height: 0 },
                shadowOpacity: 0.3,
                shadowRadius: 15,
                elevation: 6,
              }}
            >
              {isLoading ? (
                <ActivityIndicator color={ParklyTheme.accentText} />
              ) : (
                <Text className="text-[16px] font-bold text-parkly-accent-text">
                  Create Account
                </Text>
              )}
            </TouchableOpacity>

            {!!authError && (
              <Text
                testID="auth-register-error-message"
                className="mt-3 text-center text-[13px] text-parkly-error"
              >
                {authError}
              </Text>
            )}

            <View className="my-6 flex-row items-center">
              <View className="h-px flex-1 bg-parkly-surface-border" />
              <Text
                className="mx-4 text-xs font-medium uppercase text-parkly-text-secondary"
                style={{ letterSpacing: 0.6 }}
              >
                Or continue with
              </Text>
              <View className="h-px flex-1 bg-parkly-surface-border" />
            </View>

            <TouchableOpacity
              testID="auth-register-google-button"
              className="h-12 flex-row items-center justify-center gap-3 rounded-lg border border-[#0f5c1a] bg-[#051606]"
              onPress={handleUnavailable}
              activeOpacity={0.85}
            >
              <AntDesign name="google" size={20} color="#EA4335" />
              <Text className="text-[16px] font-semibold text-white">Sign up with Google</Text>
            </TouchableOpacity>
          </View>

          <View className="mt-8 flex-row items-center justify-center">
            <Text className="text-[14px] text-parkly-text-secondary">
              Already have an account?{' '}
            </Text>
            <TouchableOpacity testID="auth-go-login" onPress={() => router.push('/(auth)/login')}>
              <Text className="text-[14px] font-bold text-parkly-accent">Log in</Text>
            </TouchableOpacity>
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
