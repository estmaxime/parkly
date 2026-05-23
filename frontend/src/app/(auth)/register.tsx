import { AntDesign, Feather, MaterialCommunityIcons } from '@expo/vector-icons';
import { zodResolver } from '@hookform/resolvers/zod';
import { useRouter } from 'expo-router';
import { StatusBar } from 'expo-status-bar';
import { useEffect, useState } from 'react';
import { Controller, useForm } from 'react-hook-form';
import {
  ActivityIndicator,
  Keyboard,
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
import { trackSignup } from '@/services/firebase/analytics';
import { useAppDispatch, useAppSelector } from '@/store/hooks';
import { clearError, signInWithGoogle, signUp } from '@/store/slices/auth-slice';
import { applyAuthFieldErrors, getAuthErrorDetails } from '@/utils/auth-error';
import { type NormalizedError, normalizeError } from '@/utils/error';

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

export default function RegisterScreen() {
  const { theme } = useParklyTheme();
  const router = useRouter();
  const dispatch = useAppDispatch();
  const { status } = useAppSelector((state) => state.auth);
  const isLoading = status === 'loading';
  const [showPassword, setShowPassword] = useState(false);
  const [showConfirmPassword, setShowConfirmPassword] = useState(false);
  const [submitError, setSubmitError] = useState<NormalizedError | null>(null);
  const { isTablet, screenWidth } = useDevice();

  const orbTopSize = Math.round(screenWidth * 0.38);
  const orbBottomSize = Math.round(screenWidth * 0.29);

  const ts = {
    maxWidth: isTablet ? 600 : undefined,
    titleFontSize: isTablet ? 52 : 32,
    labelFontSize: isTablet ? 20 : 14,
    inputHeight: isTablet ? 62 : 48,
    inputFontSize: isTablet ? 20 : 14,
    buttonHeight: isTablet ? 62 : 48,
    buttonFontSize: isTablet ? 20 : 16,
  };

  const {
    control,
    handleSubmit,
    formState: { errors },
    setError,
  } = useForm<RegisterFormValues>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      fullName: '',
      email: '',
      password: '',
      confirmPassword: '',
    },
  });

  useEffect(() => {
    dispatch(clearError());
  }, [dispatch]);

  const onSubmit = async (values: RegisterFormValues): Promise<void> => {
    const { firstName, lastName } = splitFullName(values.fullName);
    dispatch(clearError());
    setSubmitError(null);
    try {
      await dispatch(
        signUp({
          firstname: firstName,
          lastname: lastName,
          email: values.email,
          password: values.password,
        }),
      ).unwrap();
      trackSignup();
    } catch (error) {
      const nextError = normalizeError(error, 'Registration failed');
      applyAuthFieldErrors(
        nextError,
        {
          fullName: [
            'fullName',
            'full_name',
            'name',
            'firstname',
            'first_name',
            'lastname',
            'last_name',
          ],
          email: ['email', 'Email', 'user_email', 'userEmail'],
          password: ['password', 'Password'],
          confirmPassword: ['confirmPassword', 'confirm_password', 'password_confirmation'],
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

  const goToLogin = (): void => {
    dispatch(clearError());
    setSubmitError(null);
    router.push('/(auth)/login');
  };

  return (
    <SafeAreaView testID="auth-register-screen" className="flex-1 bg-parkly-bg">
      <StatusBar style="light" />

      <View className="absolute inset-0" pointerEvents="none">
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{
            right: -orbTopSize * 0.5,
            top: -orbTopSize * 0.5,
            width: orbTopSize,
            height: orbTopSize,
            borderRadius: orbTopSize / 2,
          }}
        />
        <View
          className="absolute rounded-full bg-parkly-accent opacity-[0.07]"
          style={{
            left: -orbBottomSize * 0.25,
            bottom: -orbBottomSize * 0.5,
            width: orbBottomSize,
            height: orbBottomSize,
            borderRadius: orbBottomSize / 2,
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
            paddingTop: 24,
            paddingBottom: 32,
            alignItems: isTablet ? 'center' : undefined,
            justifyContent: isTablet ? 'center' : undefined,
          }}
          keyboardShouldPersistTaps="handled"
          showsVerticalScrollIndicator={false}
        >
          <View style={isTablet ? { width: '100%', maxWidth: ts.maxWidth } : undefined}>
            <Text
              className={`font-extrabold text-white${isTablet ? ' text-center' : ''}`}
              style={{
                fontSize: ts.titleFontSize,
                letterSpacing: -0.6,
                lineHeight: isTablet ? 52 : 40,
              }}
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
                <Text
                  className="mb-2 font-medium text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Full Name
                </Text>
                <Controller
                  control={control}
                  name="fullName"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.fullName ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <Feather name="user" size={16} color={theme.textSecondary} />
                      <TextInput
                        testID="auth-register-full-name-input"
                        className="ml-3 h-full flex-1 font-medium text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        value={value}
                        onBlur={onBlur}
                        onChangeText={onChange}
                        placeholder="Enter your full name"
                        placeholderTextColor={theme.textSecondary}
                        autoCapitalize="words"
                      />
                    </View>
                  )}
                />
                <AuthFieldError message={errors.fullName?.message} />
              </View>

              <View className="mb-5">
                <Text
                  className="mb-2 font-medium text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Email Address
                </Text>
                <Controller
                  control={control}
                  name="email"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.email ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <Feather name="mail" size={16} color={theme.textSecondary} />
                      <TextInput
                        testID="auth-register-email-input"
                        className="ml-3 h-full flex-1 font-medium text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        value={value}
                        onBlur={onBlur}
                        onChangeText={onChange}
                        placeholder="name@example.com"
                        placeholderTextColor={theme.textSecondary}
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

              <View className="mb-5">
                <Text
                  className="mb-2 font-medium text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Password
                </Text>
                <Controller
                  control={control}
                  name="password"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.password ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <Feather name="lock" size={16} color={theme.textSecondary} />
                      <TextInput
                        testID="auth-register-password-input"
                        className="ml-3 h-full flex-1 font-medium text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        value={value}
                        onBlur={onBlur}
                        onChangeText={onChange}
                        placeholder="Create a password"
                        placeholderTextColor={theme.textSecondary}
                        autoCapitalize="none"
                        secureTextEntry={!showPassword}
                        autoComplete="new-password"
                      />
                      <TouchableOpacity
                        testID="auth-register-password-visibility-toggle"
                        accessibilityRole="button"
                        className="ml-2 p-1"
                        onPress={() => setShowPassword((prev) => !prev)}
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

              <View className="mb-5">
                <Text
                  className="mb-2 font-medium text-parkly-text-secondary"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Confirm Password
                </Text>
                <Controller
                  control={control}
                  name="confirmPassword"
                  render={({ field: { onChange, onBlur, value } }) => (
                    <View
                      className={`flex-row items-center rounded-lg border bg-[#051606] pl-4 pr-3 ${errors.confirmPassword ? 'border-parkly-error' : 'border-[#0f5c1a]'}`}
                      style={{ height: ts.inputHeight }}
                    >
                      <MaterialCommunityIcons
                        name="lock-check-outline"
                        size={18}
                        color={theme.textSecondary}
                      />
                      <TextInput
                        testID="auth-register-confirm-password-input"
                        className="ml-3 h-full flex-1 font-medium text-white"
                        style={{ fontSize: ts.inputFontSize }}
                        value={value}
                        onBlur={onBlur}
                        onChangeText={onChange}
                        placeholder="Confirm your password"
                        placeholderTextColor={theme.textSecondary}
                        autoCapitalize="none"
                        secureTextEntry={!showConfirmPassword}
                        autoComplete="new-password"
                        returnKeyType="done"
                        onSubmitEditing={Keyboard.dismiss}
                      />
                      <TouchableOpacity
                        testID="auth-register-confirm-password-visibility-toggle"
                        accessibilityRole="button"
                        className="ml-2 p-1"
                        onPress={() => setShowConfirmPassword((prev) => !prev)}
                      >
                        <Feather
                          name={showConfirmPassword ? 'eye' : 'eye-off'}
                          size={18}
                          color={theme.textSecondary}
                        />
                      </TouchableOpacity>
                    </View>
                  )}
                />
                <AuthFieldError message={errors.confirmPassword?.message} />
              </View>

              <TouchableOpacity
                testID="auth-register-submit-button"
                className={`items-center justify-center rounded-lg bg-parkly-accent${isLoading ? ' opacity-60' : ''}`}
                activeOpacity={0.85}
                onPress={handleSubmit(onSubmit)}
                disabled={isLoading}
                style={{
                  height: ts.buttonHeight,
                  shadowColor: '#19E66F',
                  shadowOffset: { width: 0, height: 0 },
                  shadowOpacity: 0.3,
                  shadowRadius: 15,
                  elevation: 6,
                }}
              >
                {isLoading ? (
                  <ActivityIndicator color={theme.accentText} />
                ) : (
                  <Text
                    className="font-bold text-parkly-accent-text"
                    style={{ fontSize: ts.buttonFontSize }}
                  >
                    Create Account
                  </Text>
                )}
              </TouchableOpacity>

              {!!submitError && (
                <View className="mt-3">
                  <AuthErrorBanner
                    testID="auth-register-error-message"
                    fallbackTitle="Registration failed"
                    error={submitError}
                    details={getAuthErrorDetails(submitError, {
                      fullName: [
                        'fullName',
                        'full_name',
                        'name',
                        'firstname',
                        'first_name',
                        'lastname',
                        'last_name',
                      ],
                      email: ['email', 'Email', 'user_email', 'userEmail'],
                      password: ['password', 'Password'],
                      confirmPassword: [
                        'confirmPassword',
                        'confirm_password',
                        'password_confirmation',
                      ],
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
                className="flex-row items-center justify-center gap-3 rounded-lg border border-[#0f5c1a] bg-[#051606]"
                style={{ height: ts.buttonHeight }}
                onPress={onGoogleSignIn}
                activeOpacity={0.85}
                disabled={isLoading}
              >
                <AntDesign name="google" size={isTablet ? 24 : 20} color="#EA4335" />
                <Text className="font-semibold text-white" style={{ fontSize: ts.buttonFontSize }}>
                  Sign up with Google
                </Text>
              </TouchableOpacity>
            </View>

            <View className="mt-8 flex-row items-center justify-center">
              <Text className="text-parkly-text-secondary" style={{ fontSize: ts.labelFontSize }}>
                Already have an account?{' '}
              </Text>
              <TouchableOpacity testID="auth-go-login" onPress={goToLogin}>
                <Text
                  className="font-bold text-parkly-accent"
                  style={{ fontSize: ts.labelFontSize }}
                >
                  Log in
                </Text>
              </TouchableOpacity>
            </View>
          </View>
        </ScrollView>
      </KeyboardAvoidingView>
    </SafeAreaView>
  );
}
