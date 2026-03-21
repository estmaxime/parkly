import { Link } from 'expo-router';
import { Text, View } from 'react-native';

export default function ModalScreen() {
  return (
    <View
      testID="modal-screen"
      className="flex-1 items-center justify-center bg-white p-5 dark:bg-[#151718]"
    >
      <Text
        testID="modal-title"
        className="text-[32px] font-bold leading-8 text-[#11181C] dark:text-[#ECEDEE]"
      >
        This is a modal
      </Text>
      <Link href="/" dismissTo className="mt-[15px] py-[15px]">
        <Text className="text-base leading-[30px] text-[#0a7ea4]">Go to home screen</Text>
      </Link>
    </View>
  );
}
