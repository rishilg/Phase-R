'use client';

import { useEffect, useState, useRef } from "react";
import Link from "next/link";
import {
  FaInstagram,
  FaTwitter,
  FaLinkedin,
  FaYoutube,
  FaUserCircle,
} from "react-icons/fa";
import { SparklesCore } from "../../components/ui/sparkles";
import { TypewriterEffectSmooth } from "../../components/ui/typewriter-effect";

export default function LandingPage() {
  const [user, setUser] = useState<any>(null);
  const [showProfile, setShowProfile] = useState(false);
  const profileRef = useRef<HTMLDivElement>(null);

  const features = [
    {
      name: "Physical Fitness",
      desc: "Track your workouts, reps, sets, and rest times in real-time.",
      img: "/landing_page/landing_gym.png",
      route: "/gym",
    },
    {
      name: "Nutrition",
      desc: "Access personalized meal plans and track your macros daily.",
      img: "/landing_page/landing_nutrition.png",
      route: "/nutrition",
    },
    {
      name: "Community",
      desc: "Join a community of athletes and get inspired by real transformations.",
      img: "/landing_page/landing_cricket.png",
      route: "/sports",
    },
    {
      name: "Mental Health",
      desc: "True strength is not just built in the body, but also nurtured in the mind.",
      img: "/landing_page/landing_mental_health.png",
      route: "/mental-health",
    },
  ];

  useEffect(() => {
    const storedUser = localStorage.getItem("user");
    if (storedUser) {
      setUser(JSON.parse(storedUser));
    }
  }, []);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (
        profileRef.current &&
        !profileRef.current.contains(event.target as Node)
      ) {
        setShowProfile(false);
      }
    };
    document.addEventListener("mousedown", handleClickOutside);
    return () =>
      document.removeEventListener("mousedown", handleClickOutside);
  }, []);

  const handleLogout = () => {
    localStorage.removeItem("user");
    window.location.href = "/login";
  };

  return (
    <div className="bg-black text-white min-h-screen font-sans">

      {/* Navbar */}
      <nav className="flex justify-between items-center px-10 py-6 bg-black border-b border-gray-800 sticky top-0 z-50">
 <h1 className="flex items-center space-x-3 text-3xl md:text-4xl font-extrabold text-white">
  <img
    src="/landing_page/Logo.jpg"
    alt="Phase-Rev Logo"
    className="w-10 h-10 md:w-12 md:h-12 rounded-full object-cover"
  />
  <span>Phase-Rev</span>
</h1>

  <div className="space-x-12 text-lg">
    <Link href="#" className="hover:text-green-400">Home</Link>
    <Link href="#features" className="hover:text-green-400">Features</Link>
    <Link href="/login" className="hover:text-green-400">Log In</Link>
  </div>

        {user && (
          <div className="relative" ref={profileRef}>
            <button
              onClick={() => setShowProfile(prev => !prev)}
              className="flex items-center space-x-2 px-4 py-2 bg-white text-black rounded-full shadow-md hover:bg-gray-100"
            >
              <FaUserCircle className="text-xl" />
              <span className="font-semibold text-sm">{user.firstName || user.name}</span>
            </button>
            {showProfile && (
              <div className="absolute right-0 mt-2 bg-white text-black rounded-lg shadow-lg w-64 p-4 text-sm space-y-2">
                <div><strong>Name:</strong> {user.firstName || user.name}</div>
                <div><strong>Email:</strong> {user.email}</div>
                {user.age && <div><strong>Age:</strong> {user.age}</div>}
                <button
                  onClick={handleLogout}
                  className="w-full mt-3 bg-red-500 text-white py-2 rounded hover:bg-red-600"
                >
                  Logout
                </button>
              </div>
            )}
          </div>
        )}
      </nav>

      {/* Hero Section */}
      <section className="h-screen w-full bg-black flex flex-col items-center justify-center overflow-hidden relative">
        <SparklesCore
          background="transparent"
          minSize={0.4}
          maxSize={1}
          particleDensity={100}
          className="w-full h-full absolute"
          particleColor="#FFFFFF"
        />
        <div className="absolute inset-0 z-0 bg-black [mask-image:radial-gradient(circle,transparent_20%,black)]" />

        {/* Animated Headings One Below Another */}
        <div className="text-center space-y-4 z-10 mb-8">
          <h1 className="text-4xl md:text-6xl lg:text-8xl font-bold text-green-400">
            Rework.
          </h1>
          <h1 className="text-4xl md:text-6xl lg:text-8xl font-bold text-green-400 opacity-60">
            Rebuild.
          </h1>
          <h1 className="text-4xl md:text-6xl lg:text-8xl font-bold text-green-400 opacity-20">
            Revitalize.
          </h1>
        </div>

        <button className="z-10 bg-green-500 hover:bg-green-600 text-black font-bold px-10 py-4 text-lg sm:text-xl rounded-full shadow-lg transition-all duration-300">
          Get Started – It’s Free!
        </button>
      </section>

      {/* Features Section */}
      <section id="features" className="py-8 px-4 sm:px-8 md:px-16 bg-black">
        <div className="space-y-10 max-w-6xl mx-auto">
          {features.map((feature, index) => (
            <Link href={feature.route} key={index}>
              <div
                className={`bg-[#111] border border-gray-700 rounded-2xl px-6 py-6 flex flex-col sm:flex-row items-center justify-between gap-6 hover:shadow-lg transition-all cursor-pointer 
                ${index % 2 === 1 ? 'sm:flex-row-reverse' : 'sm:flex-row'}`}
              >
                {/* Image */}
                <img
                  src={feature.img}
                  alt={feature.name}
                  className="w-full max-w-xs sm:max-w-md h-40 sm:h-48 rounded-xl object-cover"
                />

                {/* Centralized Text */}
                <div className="text-center sm:text-center flex-1">
                  <h3 className="text-3.5xl sm:text-5xl font-bold text-green-400">
                    {feature.name}
                  </h3>
                  <p className="text-white text-xl sm:text-2xl mt-4 leading-relaxed">
                    {feature.desc}
                  </p>
                </div>
              </div>
            </Link>
          ))}
        </div>
      </section>

      {/* Signup Section */}
      {/* Signup Section */}
<section className="px-6 py-20 text-center bg-[#0c0c0c]">
  <h2 className="text-4xl sm:text-5xl font-extrabold mb-10 text-green-400">
    Join Phase-R Now
  </h2>
  <form className="space-y-6 max-w-xl mx-auto">
    <input
      type="text"
      placeholder="Enter Your Username"
      className="w-full px-6 py-4 rounded-full bg-white text-black text-lg shadow-md focus:outline-none focus:ring-2 focus:ring-green-500"
    />
    <input
      type="email"
      placeholder="Enter Your Email Address"
      className="w-full px-6 py-4 rounded-full bg-white text-black text-lg shadow-md focus:outline-none focus:ring-2 focus:ring-green-500"
    />
    <input
      type="password"
      placeholder="Enter Your Password"
      className="w-full px-6 py-4 rounded-full bg-white text-black text-lg shadow-md focus:outline-none focus:ring-2 focus:ring-green-500"
    />
    <button
      className="w-full bg-green-500 hover:bg-green-600 text-black font-bold py-4 text-xl rounded-full shadow-lg transition-all duration-300"
    >
      Sign Me Up
    </button>
  </form>
</section>

      {/* Footer (Commented Out) */}
      {/*
      <footer className="text-center py-6 border-t border-gray-800">
        <div className="flex justify-center space-x-6 mb-4 text-xl text-white">
          <a href="https://instagram.com" target="_blank" rel="noopener noreferrer"><FaInstagram /></a>
          <a href="https://x.com" target="_blank" rel="noopener noreferrer"><FaTwitter /></a>
          <a href="https://linkedin.com" target="_blank" rel="noopener noreferrer"><FaLinkedin /></a>
          <a href="https://youtube.com" target="_blank" rel="noopener noreferrer"><FaYoutube /></a>
        </div>
        <p className="text-sm text-gray-500">
          © 2025 Phase-Rev | Built for Transformation | #PHASEREvolution
        </p>
      </footer>
      */}

    </div>
  );
}
