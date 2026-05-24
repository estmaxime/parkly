import { AntDesign, Feather } from '@expo/vector-icons';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  ActivityIndicator,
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

import { AuthErrorBanner } from '@/components/auth/auth-error-banner';
import { AuthFieldError } from '@/components/auth/auth-field-error';
import { useDevice } from '@/hooks/use-device';
import { useParklyTheme } from '@/hooks/use-parkly-theme';
import { trackLogin } from '@/services/firebase/analytics';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { clearError, signIn, signInWithGoogle } from '@/store/slices/auth-slice';
import { applyAuthFieldErrors, getAuthErrorDetails } from '@/utils/auth-error';
import { type NormalizedError, normalizeError } from '@/utils/error';

const ORB_LARGE_RIGHT_OFFSET_RATIO = 0.22;
const ORB_LARGE_TOP_OFFSET_RATIO = 0.29;
const ORB_SMALL_LEFT_OFFSET_RATIO = 0.13;
const ORB_SMALL_TOP_FROM_LARGE_RATIO = 0.59;

const loginSchema = z.object({
  email: z.string().email('Enter a valid email address'),
  password: z.string().min(6, 'Password must be at least 6 characters'),
});

type LoginFormValues = z.infer<typeof loginSchema>;

export default function LoginScreen() {
  const { theme } = useParklyTheme();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { status } = useAppSelector((s) => s.auth);
  const isLoading = status === 'loading';
  const [showPassword, setShowPassword] = useState(false);
  const [submitError, setSubmitError] = useState<NormalizedError | null>(null);
  const { isTablet, screenWidth } = useDevice();

  const orbLargeSize = Math.round(screenWidth * 0.9);
  const orbSmallSize = Math.round(screenWidth * 0.45);

  const ts = {
    maxWidth: isTablet ? 580 : undefined,
    logoSize: isTablet ? 96 : 64,
    logoFontSize: isTablet ? 48 : 32,
    titleFontSize: isTablet ? 56 : 30,
    subtitleFontSize: isTablet ? 20 : 14,
    labelFontSize: isTablet ? 18 : 12,
    inputHeight: isTablet ? 70 : 58,
    inputFontSize: isTablet ? 20 : 16,
    buttonHeight: isTablet ? 70 : 58,
    buttonFontSize: isTablet ? 24 : 18,
  };

  const {
    control,
    handleSubmit,
    formState: { errors },
    setError,
  } = useForm<LoginFormValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { email: '', password: '' },
  });

  useEffect(() => {
    dispatch(clearError());
  }, [dispatch]);

  const onSubmit = async (values: LoginFormValues): Promise<void> => {
    dispatch(clearError());
    setSubmitError(null);
    try {
      await dispatch(signIn(values)).unwrap();
      trackLogin();
    } catch (error) {
      const nextError = normalizeError(error, 'Authentication failed');
      applyAuthFieldErrors(
        nextError,
        {
          email: ['email', 'Email', 'user_email', 'userEmail'],
          password: ['password', 'Password'],
        },
        setError,
      );
      setSubmitError(nextError);
    }
  };

  const onGoogleSignIn = async (): Promise<void> => {
    dispatch(clearError());
    setSubmitError(null);
    try {
      await dispatch(signInWithGoogle()).unwrap();
    } catch (error) {
      setSubmitError(normalizeError(error, 'Google sign in failed'));
    }
  };

  const goToRegister = (): void => {
    dispatch(clearError());
    setSubmitError(null);
    router.push('/(auth)/register');
  };

  return (
    <SafeAreaView testID="auth-login-screen" className="flex-1 bg-parkly-bg">
      <StatusBar style="light" />

      {/* Background decorative orbs */}
      <View className="absolute inset-0" pointerEvents="none">
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{
            right: -orbLargeSize * ORB_LARGE_RIGHT_OFFSET_RATIO,
            top: -orbLargeSize * ORB_LARGE_TOP_OFFSET_RATIO,
            width: orbLargeSize,
            height: orbLargeSize,
            borderRadius: orbLargeSize / 2,
          }}
        />
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.05]"
          style={{
            left: -orbSmallSize * ORB_SMALL_LEFT_OFFSET_RATIO,
            top: orbLargeSize * ORB_SMALL_TOP_FROM_LARGE_RATIO,
            width: orbSmallSize,
            height: orbSmallSize,
            borderRadius: orbSmallSize / 2,
          }}
        />
      </View>

      <KeyboardAvoidingView
        behavior={Platform.OS === 'ios' ? 'padding' : 'height'}
        className="flex-1"
      >
        <ScrollView
          contentContainerStyle={{
            flexGrow: 1,
            paddingHorizontal: isTablet ? 40 : 24,
            paddingBottom: 32,
            justifyContent: 'center',
            alignItems: isTablet ? 'center' : undefined,
          }}
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
        >
          <View style={isTablet ? { width: '100%', maxWidth: ts.maxWidth } : undefined}>
            {/* Logo */}
            <View className="mb-6 mt-6 items-center">
              <View
                className="items-center justify-center rounded-2xl bg-parkly-accent"
                style={{
                  width: ts.logoSize,
                  height: ts.logoSize,
                  shadowColor: '#38FF14',
                  shadowOffset: { width: 0, height: 10 },
                  shadowOpacity: 0.4,
                  shadowRadius: 15,
                  elevation: 10,
                }}
              >
                <Text
                  style={{ fontSize: ts.logoFontSize }}
                  className="font-bold text-parkly-accent-text"
                >
                  P
                </Text>
              </View>
            </View>

            {/* Welcome */}
            <View className="mb-8 items-center">
              <Text
                className="mb-2 font-extrabold text-white"
                style={{ fontSize: ts.titleFontSize, letterSpacing: -0.75 }}
              >
                Welcome back
              </Text>
              <Text
                className="text-center text-parkly-text-secondary"
                style={{ fontSize: ts.subtitleFontSize }}
              >
                Find your spot or rent your space.
              </Text>
            </View>

            {/* Form */}
            <View className="mb-6">
              {/* Email */}
              <View className="mb-5">
                <Text
                  className="mb-2 font-semibold text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Email address
                </Text>
                <Controller
                  control={control}
                  name="email"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-parkly border bg-parkly-input-bg pl-3 pr-[14px] ${errors.email ? 'border-parkly-error' : 'border-parkly-input-border'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <View className="mr-[10px] w-6 items-center">
                        <Feather name="mail" size={16} color={theme.textSecondary} />
                      </View>
                      <TextInput
                        testID="auth-email-input"
                        className="h-full flex-1 text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        placeholder="name@example.com"
                        placeholderTextColor={theme.textMuted}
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
                <AuthFieldError message={errors.email?.message} />
              </View>

              {/* Password */}
              <View className="mb-5">
                <Text
                  className="mb-2 font-semibold text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Password
                </Text>
                <Controller
                  control={control}
                  name="password"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-parkly border bg-parkly-input-bg pl-3 pr-[14px] ${errors.password ? 'border-parkly-error' : 'border-parkly-input-border'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <View className="mr-[10px] w-6 items-center">
                        <Feather name="lock" size={16} color={theme.textSecondary} />
                      </View>
                      <TextInput
                        testID="auth-password-input"
                        className="h-full flex-1 text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        placeholder="••••••••"
                        placeholderTextColor={theme.textMuted}
                        value={value}
                        onChangeText={onChange}
                        onBlur={onBlur}
                        secureTextEntry={!showPassword}
                        autoComplete="current-password"
                        returnKeyType="done"
                        onSubmitEditing={handleSubmit(onSubmit)}
                      />
                      <TouchableOpacity
                        testID="auth-password-visibility-toggle"
                        onPress={() => setShowPassword((v) => !v)}
                        className="ml-1 p-[6px]"
                      >
                        <Feather
                          name={showPassword ? 'eye' : 'eye-off'}
                          size={18}
                          color={theme.textSecondary}
                        />
                      </TouchableOpacity>
                    </View>
                  )}
                />
                <AuthFieldError message={errors.password?.message} />
              </View>

              {!!submitError && (
                <View className="mb-4">
                  <AuthErrorBanner
                    testID="auth-error-message"
                    fallbackTitle="Login failed"
                    error={submitError}
                    details={getAuthErrorDetails(submitError, {
                      email: ['email', 'Email', 'user_email', 'userEmail'],
                      password: ['password', 'Password'],
                    })}
                    actionLabel="Try again"
                    onAction={handleSubmit(onSubmit)}
                    isTablet={isTablet}
                    onDismiss={() => {
                      setSubmitError(null);
                      dispatch(clearError());
                    }}
                  />
                </View>
              )}

              <TouchableOpacity
                testID="auth-submit-button"
                className={`mt-2 items-center justify-center rounded-parkly bg-parkly-accent${isLoading ? ' opacity-60' : ''}`}
                style={{
                  height: ts.buttonHeight,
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
                  <ActivityIndicator color={theme.accentText} />
                ) : (
                  <Text
                    className="font-bold text-parkly-accent-text"
                    style={{ fontSize: ts.buttonFontSize, letterSpacing: 0.3 }}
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
              testID="auth-google-button"
              className="mb-8 flex-row items-center justify-center gap-3 rounded-parkly bg-white"
              style={{ height: ts.buttonHeight }}
              activeOpacity={0.8}
              onPress={onGoogleSignIn}
              disabled={isLoading}
            >
              <AntDesign name="google" size={isTablet ? 24 : 20} color="#EA4335" />
              <Text className="font-bold text-[#0a0f0a]" style={{ fontSize: ts.subtitleFontSize }}>
                Continue with Google
              </Text>
            </TouchableOpacity>

            {/* Footer */}
            <View className="flex-row items-center justify-center">
              <Text
                className="text-parkly-text-secondary"
                style={{ fontSize: ts.subtitleFontSize }}
              >
                New to Parkly?{' '}
              </Text>
              <TouchableOpacity testID="auth-sign-up" onPress={goToRegister}>
                <Text
                  className="font-bold text-parkly-accent"
                  style={{ fontSize: ts.subtitleFontSize }}
                >
                  Sign up
                </Text>
              </TouchableOpacity>
            </View>
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
