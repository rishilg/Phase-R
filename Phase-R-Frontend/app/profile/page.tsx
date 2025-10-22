'use client';

import { useEffect } from 'react';
import { useRouter } from 'next/navigation';

const ProfilePage = () => {
  const router = useRouter();

  useEffect(() => {
    const storedUser = localStorage.getItem("user");

    if (storedUser) {
      // Redirect to home if user is logged in
      router.push('/');
    } else {
      // Else back to login
      router.push('/login');
    }
  }, [router]);

  return null;
};

export default ProfilePage;
