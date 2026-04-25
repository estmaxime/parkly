import { Redirect } from 'expo-router';

import { useAppSelector } from '@/store/hooks';

export default function TabsIndexRedirect() {
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');

  return <Redirect href={isAdmin ? '/admin' : '/explore'} />;
}
