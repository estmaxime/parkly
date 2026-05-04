import { useEffect, useMemo, useState } from 'react';
import { Modal, ScrollView, StyleSheet, Text, TouchableOpacity, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';

import { useParklyTheme } from '@/hooks/use-parkly-theme';

export type BookingTimeSlot = {
  disabled?: boolean;
  label: string;
  minutes: number;
};

type Props = {
  selectedMinutes: number;
  slots: BookingTimeSlot[];
  title?: string;
  visible: boolean;
  onApply: (minutes: number) => void;
  onCancel: () => void;
};

export function SelectTimeModal({
  selectedMinutes,
  slots,
  title = 'Select time',
  visible,
  onApply,
  onCancel,
}: Props) {
  const insets = useSafeAreaInsets();
  const { theme } = useParklyTheme();
  const [draftMinutes, setDraftMinutes] = useState(selectedMinutes);

  useEffect(() => {
    if (visible) {
      setDraftMinutes(selectedMinutes);
    }
  }, [selectedMinutes, visible]);

  const selectedSlot = useMemo(
    () => slots.find((slot) => slot.minutes === draftMinutes && !slot.disabled),
    [draftMinutes, slots],
  );

  return (
    <Modal animationType="fade" transparent visible={visible} onRequestClose={onCancel}>
      <View style={[styles.backdrop, { backgroundColor: theme.overlayScrim }]}>
        <TouchableOpacity
          accessibilityRole="button"
          activeOpacity={1}
          onPress={onCancel}
          style={StyleSheet.absoluteFill}
        />

        <View
          style={[
            styles.card,
            {
              backgroundColor: theme.surface,
              marginBottom: Math.max(insets.bottom, 20),
              marginTop: Math.max(insets.top, 20),
            },
          ]}
        >
          <Text style={[styles.title, { color: theme.textPrimary }]}>{title}</Text>

          <ScrollView
            showsVerticalScrollIndicator={false}
            contentContainerStyle={styles.slotsContent}
            style={styles.slots}
          >
            {slots.map((slot) => {
              const isSelected = slot.minutes === draftMinutes && !slot.disabled;
              const isDisabled = !!slot.disabled;

              return (
                <TouchableOpacity
                  key={`${slot.minutes}-${slot.disabled ? 'disabled' : 'enabled'}`}
                  accessibilityRole="button"
                  accessibilityState={{ disabled: isDisabled, selected: isSelected }}
                  activeOpacity={0.78}
                  disabled={isDisabled}
                  onPress={() => setDraftMinutes(slot.minutes)}
                  style={[
                    styles.slot,
                    {
                      backgroundColor: theme.inputBackground,
                      borderColor: isSelected ? theme.accent : 'transparent',
                    },
                    isSelected && {
                      borderWidth: 2,
                      elevation: 4,
                      shadowColor: theme.accent,
                      shadowOffset: { width: 0, height: 0 },
                      shadowOpacity: 0.15,
                      shadowRadius: 8,
                    },
                    isDisabled && styles.slotDisabled,
                  ]}
                >
                  <Text
                    style={[
                      styles.slotTime,
                      {
                        color: isDisabled ? theme.textSecondary : theme.textPrimary,
                        fontWeight: isSelected ? '800' : '400',
                      },
                    ]}
                  >
                    {slot.label}
                  </Text>

                  {isSelected ? (
                    <View style={[styles.radioOuter, { borderColor: theme.accent }]}>
                      <View style={[styles.radioInner, { backgroundColor: theme.accent }]} />
                    </View>
                  ) : (
                    <Text
                      style={[
                        styles.slotStatus,
                        { color: isDisabled ? theme.textSecondary : theme.accent },
                      ]}
                    >
                      {isDisabled ? 'BOOKED' : 'AVAILABLE'}
                    </Text>
                  )}
                </TouchableOpacity>
              );
            })}
          </ScrollView>

          <View style={[styles.footer, { backgroundColor: theme.surface }]}>
            <TouchableOpacity
              accessibilityRole="button"
              activeOpacity={0.82}
              onPress={onCancel}
              style={[styles.cancelButton, { backgroundColor: theme.inputBackground }]}
            >
              <Text style={[styles.cancelText, { color: theme.textSecondary }]}>Cancel</Text>
            </TouchableOpacity>

            <TouchableOpacity
              accessibilityRole="button"
              activeOpacity={0.82}
              disabled={!selectedSlot}
              onPress={() => {
                if (selectedSlot) {
                  onApply(selectedSlot.minutes);
                }
              }}
              style={[
                styles.applyButton,
                { backgroundColor: theme.accent, shadowColor: theme.accent },
                !selectedSlot && styles.applyButtonDisabled,
              ]}
            >
              <Text style={[styles.applyText, { color: theme.accentText }]}>Apply</Text>
            </TouchableOpacity>
          </View>
        </View>
      </View>
    </Modal>
  );
}

const styles = StyleSheet.create({
  applyButton: {
    alignItems: 'center',
    borderRadius: 16,
    elevation: 8,
    flex: 1,
    justifyContent: 'center',
    minHeight: 54,
    shadowOffset: { width: 0, height: 4 },
    shadowOpacity: 0.3,
    shadowRadius: 10,
  },
  applyButtonDisabled: {
    opacity: 0.45,
  },
  applyText: {
    fontSize: 14,
    fontWeight: '800',
    letterSpacing: 1.4,
    lineHeight: 20,
    textTransform: 'uppercase',
  },
  backdrop: {
    alignItems: 'center',
    flex: 1,
    justifyContent: 'center',
    paddingHorizontal: 16,
  },
  cancelButton: {
    alignItems: 'center',
    borderRadius: 16,
    flex: 1,
    justifyContent: 'center',
    minHeight: 54,
  },
  cancelText: {
    fontSize: 14,
    fontWeight: '800',
    letterSpacing: 1.4,
    lineHeight: 20,
    textTransform: 'uppercase',
  },
  card: {
    borderRadius: 24,
    maxHeight: 796,
    maxWidth: 384,
    overflow: 'hidden',
    paddingHorizontal: 24,
    paddingTop: 32,
    shadowColor: '#000000',
    shadowOffset: { width: 0, height: 25 },
    shadowOpacity: 0.25,
    shadowRadius: 50,
    width: '100%',
  },
  footer: {
    flexDirection: 'row',
    gap: 16,
    paddingBottom: 32,
    paddingTop: 24,
  },
  radioInner: {
    borderRadius: 999,
    height: 12,
    width: 12,
  },
  radioOuter: {
    alignItems: 'center',
    borderRadius: 999,
    borderWidth: 2,
    height: 24,
    justifyContent: 'center',
    width: 24,
  },
  slot: {
    alignItems: 'center',
    borderRadius: 16,
    borderWidth: 1,
    flexDirection: 'row',
    justifyContent: 'space-between',
    minHeight: 70,
    paddingHorizontal: 25,
    paddingVertical: 20,
  },
  slotDisabled: {
    opacity: 0.4,
  },
  slotStatus: {
    fontSize: 10,
    fontWeight: '800',
    letterSpacing: 0.5,
    lineHeight: 15,
  },
  slotTime: {
    fontSize: 18,
    lineHeight: 28,
  },
  slots: {
    maxHeight: 570,
  },
  slotsContent: {
    gap: 16,
    paddingTop: 24,
  },
  title: {
    fontSize: 24,
    fontWeight: '800',
    letterSpacing: 2.4,
    lineHeight: 32,
    textAlign: 'center',
    textTransform: 'uppercase',
  },
});
