import { type Href, Redirect } from 'expo-router';

import { useAppSelector } from '@/store/hooks';

export default function TabsIndexRedirect() {
  const isAdmin = useAppSelector((state) => state.auth.user?.role === 'admin');
  const redirectHref = (isAdmin ? '/admin' : '/explore') as Href;

  return <Redirect href={redirectHref} />;
}
