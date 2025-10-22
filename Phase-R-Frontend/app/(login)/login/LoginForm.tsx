'use client';

import { useState, FormEvent, useEffect } from "react";
import Image from "next/image";
import { Poppins, Montserrat } from "next/font/google";
import GoogleIcon from "@mui/icons-material/Google";
import FacebookIcon from "@mui/icons-material/Facebook";
import AppleIcon from "@mui/icons-material/Apple";
import { RiLockPasswordLine } from "react-icons/ri";
import Link from "next/link";
import { useAuthStore } from "@/app/store/store";
import { useRouter } from "next/navigation";

const poppins = Poppins({ subsets: ["latin"], weight: ["400", "700"] });
const montserrat = Montserrat({ subsets: ["latin"], weight: ["400", "700"] });

const LoginForm = () => {
	const { setIsAuthenticated } = useAuthStore((state) => ({
		setIsAuthenticated: state.setIsAuthenticated,
	}));

	const { push } = useRouter();

	const [email, setEmail] = useState("");
	const [password, setPassword] = useState("");
	const [divState, setDivState] = useState("active");
	const [errState, setErrState] = useState("error-free");
	const [errMsg, setErrMsg] = useState("");
	const [loadingMessage, setLoadingMessage] = useState("Logging In...");

	// ✅ Redirect if already logged in (based on localStorage, not Zustand only)
	useEffect(() => {
		const storedUser = localStorage.getItem("user");
		if (storedUser) {
			setIsAuthenticated(true);
			push("/profile");
		}
	}, [push, setIsAuthenticated]);

	const onHandleSubmit = async (event: FormEvent<HTMLFormElement>) => {
		event.preventDefault();
		setDivState("loading");

		if (!email || !password) {
			setErrState("error");
			setErrMsg("Please fill in all fields.");
			setDivState("active");
			return;
		}

		try {
			const response = await fetch('http://localhost:5000/users/login', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ email, password }),
				credentials: 'include'
			});

			const data = await response.json();

			if (response.ok) {
				localStorage.setItem("user", JSON.stringify(data.user));
				setLoadingMessage("Login successful. Redirecting...");
				setIsAuthenticated(true);
				push("/profile");
			} else {
				setErrState("error");
				setErrMsg(data.message || "Login failed");
				setDivState("active");
			}
		} catch (error) {
			console.error("Login error:", error);
			setErrState("error");
			setErrMsg("An unexpected error occurred.");
			setDivState("active");
		}
	};

	const handleGoogleLogin = () => {
		window.location.href = "http://localhost:5000/auth/google";
	};

	return (
		<div className="relative min-h-screen bg-cover bg-center bg-fixed">
			<video
				src="/login_page/signup_page_bg_vid.mp4"
				autoPlay
				loop
				muted
				playsInline
				style={{
					position: "absolute",
					top: 0,
					left: 0,
					width: "100%",
					height: "100%",
					objectFit: "cover",
					zIndex: -1,
				}}
			></video>
			<div className="absolute inset-0 bg-black opacity-50"></div>

			{divState === "active" ? (
				<div className="flex justify-center items-center w-full h-full">
					<div className="bg-[#00000099] backdrop-blur w-full max-w-xs sm:max-w-sm md:max-w-md lg:max-w-md xl:max-w-lg px-4 sm:px-8 md:px-12 lg:px-16 py-6 rounded-lg mt-16 mb-6">
						<div className="text-lg sm:text-xl md:text-2xl mb-4 text-white">
							<h1 className={`${poppins.className} font-bold`}>PHASE-R</h1>
							<h2 className={`${poppins.className} text-sm`}>Welcome Back!</h2>
						</div>

						<form className="mt-8 text-sm" onSubmit={onHandleSubmit}>
							<div className="flex gap-2 items-center border-b-2 border-dashed my-4">
								<Image
									src="/login_page/login-form-icon.svg"
									alt="mail icon"
									width={30}
									height={30}
								/>
								<input
									type="email"
									placeholder="johnson@gmail.com"
									value={email}
									onChange={(e) => setEmail(e.target.value)}
									className="font-bold w-full p-2 outline-none bg-transparent placeholder:text-white text-white"
								/>
							</div>

							<div className="flex gap-2 items-center border-b-2 border-dashed my-4">
								<div className="w-[30px] h-[30px] flex items-center justify-center transform scale-75">
									<RiLockPasswordLine className="text-white w-[35px] h-[35px]" />
								</div>
								<input
									type="password"
									placeholder="Enter Password"
									value={password}
									onChange={(e) => setPassword(e.target.value)}
									className="font-bold w-full p-2 outline-none bg-transparent placeholder:text-white text-white"
								/>
							</div>

							{errState === 'error' && (
								<h1 className="font-bold text-red-500 text-xs">{errMsg}</h1>
							)}

							<button
								type="submit"
								className={`${montserrat.className} mt-8 group font-bold bg-transparent text-white border-2 border-white transition-all ease-in-out hover:text-black hover:bg-white py-3 px-5 rounded-full flex items-center gap-2 mx-auto`}
							>
								Continue <span className="text-lg group-hover:translate-x-1">&rarr;</span>
							</button>
						</form>

						<div className="flex justify-center items-center gap-5 text-center my-8 text-white">
							<div className="h-[1px] w-full bg-line-white"></div>
							<p className="text-xs">OR</p>
							<div className="h-[1px] w-full bg-line-white"></div>
						</div>

						<div className="flex justify-center items-center gap-4 my-8">
							<div
								onClick={handleGoogleLogin}
								className="cursor-pointer border-2 border-white rounded-full p-3 group transition-all ease-in-out hover:bg-white text-white hover:text-black"
							>
								<GoogleIcon className="group-hover:scale-110" />
							</div>
							<div className="border-2 border-white rounded-full p-3 group transition-all ease-in-out hover:bg-white text-white hover:text-black">
								<FacebookIcon className="group-hover:scale-110" />
							</div>
							<div className="border-2 border-white rounded-full p-3 group transition-all ease-in-out hover:bg-white text-white hover:text-black">
								<AppleIcon className="group-hover:scale-110" />
							</div>
						</div>

						<div className="my-8 text-center text-white">
							<h1>
								Don't have an account?{" "}
								<Link href="/signup" className="font-bold text-sm hover-underline-animation">
									Register Now
								</Link>
							</h1>
							<h1>
								Forgot password?{" "}
								<Link href="/forgot-password" className="font-bold text-sm hover-underline-animation">
									Click here
								</Link>
							</h1>
						</div>
					</div>
				</div>
			) : (
				<div className="bg-[#000000E8] backdrop-blur-lg absolute top-0 left-0 right-0 bottom-0 my-auto mx-auto w-full max-w-lg px-8 py-6 rounded-lg flex flex-col items-center justify-center text-white">
					<h1>Loading</h1>
					<h2>{loadingMessage}</h2>
				</div>
			)}
		</div>
	);
};

export default LoginForm;
