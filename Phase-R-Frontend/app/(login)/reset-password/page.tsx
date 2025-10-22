'use client';

import { useState, FormEvent } from 'react';
import { Poppins, Montserrat } from 'next/font/google';
import Link from 'next/link';

const poppins = Poppins({ subsets: ['latin'], weight: ['400', '700'] });
const montserrat = Montserrat({ subsets: ['latin'], weight: ['400', '700'] });

export default function ResetPassword() {
  const [email, setEmail] = useState('');
  const [otp, setOtp] = useState('');
  const [newPassword, setNewPassword] = useState('');
  const [message, setMessage] = useState('');
  const [error, setError] = useState('');

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault();
    setMessage('');
    setError('');

    try {
      const res = await fetch('http://localhost:5000/users/reset-password', {
        method: 'POST',
        body: JSON.stringify({ email, otp, newPassword }),
        headers: {
          'Content-Type': 'application/json',
        },
      });

      const data = await res.json();

      if (res.ok) {
        setMessage(data.message);
      } else {
        setError(data.message || 'Password reset failed');
      }
    } catch (err) {
      setError('Server error. Try again later.');
    }
  };

  return (
    <div className="relative min-h-screen bg-cover bg-center bg-fixed">
      <video
        src="/login_page/signup_page_bg_vid.mp4"
        autoPlay
        loop
        muted
        playsInline
        className="absolute top-0 left-0 w-full h-full object-cover -z-10"
      />
      <div className="absolute inset-0 bg-black opacity-50 -z-10" />
      <div className="flex justify-center items-center w-full h-full">
        <div className="bg-[#00000099] backdrop-blur w-full max-w-md px-8 py-6 rounded-lg mt-16 mb-6 text-white">
          <h1 className={`${poppins.className} font-bold text-xl mb-2`}>Reset Password</h1>
          <p className="text-sm mb-6">Enter your email, OTP, and new password</p>
          <form onSubmit={handleSubmit} className="space-y-4">
            <input
              type="email"
              placeholder="your@email.com"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              required
              className="w-full px-4 py-2 rounded bg-transparent border-2 border-white text-white placeholder:text-white outline-none"
            />
            <input
              type="text"
              placeholder="Enter OTP"
              value={otp}
              onChange={(e) => setOtp(e.target.value)}
              required
              className="w-full px-4 py-2 rounded bg-transparent border-2 border-white text-white placeholder:text-white outline-none"
            />
            <input
              type="password"
              placeholder="Enter new password"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              required
              className="w-full px-4 py-2 rounded bg-transparent border-2 border-white text-white placeholder:text-white outline-none"
            />
            <button
              type="submit"
              className={`${montserrat.className} font-bold bg-transparent border-2 border-white text-white hover:bg-white hover:text-black py-2 rounded-full w-full`}
            >
              Reset Password
            </button>
          </form>
          {message && <p className="text-green-400 mt-4">{message}</p>}
          {error && <p className="text-red-400 mt-4">{error}</p>}
          <div className="mt-4 text-sm text-center">
            <Link href="/login" className="hover:underline">Back to Login</Link>
          </div>
        </div>
      </div>
    </div>
  );
}
