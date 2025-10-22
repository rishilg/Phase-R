"use client";

import React from "react";
import PageHeader from "@/app/(user)/PageHeader";
import Link from "next/link";

export default function Cricket() {
    const Card = ({ text, link }: { text: string; link: string }) => (
        <Link href={link}>
            <div className="bg-black text-white text-center px-10 py-16 rounded-xl font-bold shadow-lg hover:scale-105 transition-transform cursor-pointer w-full text-xl md:text-2xl">
                {text}
            </div>
        </Link>
    );

    const UploadCard = ({ text }: { text: string }) => {
        const handleFileUpload = async (e: React.ChangeEvent<HTMLInputElement>) => {
            const file = e.target.files?.[0];
            if (!file) return;

            const formData = new FormData();
            formData.append("video", file);

            try {
                const res = await fetch("http://localhost:5000/upload-cricket-video", {
                    method: "POST",
                    body: formData,
                });

                if (!res.ok) {
                    throw new Error("Upload failed");
                }

                const result = await res.json();
                alert(`Upload successful: ${result.filename}`);
            } catch (error) {
                console.error(error);
                alert("Video upload failed.");
            }
        };

        return (
            <div className="bg-black text-white text-center px-10 py-16 rounded-xl font-bold shadow-lg hover:scale-105 transition-transform w-full text-xl md:text-2xl">
                <label htmlFor="video-upload" className="cursor-pointer block">
                    {text}
                    <input
                        id="video-upload"
                        type="file"
                        accept="video/*"
                        className="hidden"
                        onChange={handleFileUpload}
                    />
                </label>
            </div>
        );
    };

    return (
        <div>
            <PageHeader
                headerColor="bg-[#28AABD]"
                headerHeading="Cricket"
                headerDesc="Cricket is a very old game which requires the utmost of wits, tenacity and discipline combined with a high skill level either with the bat, ball or both"
                bgImage={"/sports_page/cricket/hero.svg"}
                headerSubtextArray={["Strategy", "Patience", "Resilience"]}
            />

            <div className="bg-gradient-to-b from-[#000000] via-[#28AABD] to-[#071c1f] min-h-screen py-20 md:py-30 lg:py-40 space-y-32">

                {/* Batting Section - Image Right */}
                <div className="flex flex-col-reverse lg:flex-row items-center justify-between gap-8 px-6 lg:px-20">
                    <div className="flex flex-col gap-6 w-full lg:w-1/2">
                        <UploadCard text="UPLOAD YOUR BATTING VIDEOS" />
                        <div className="flex flex-col md:flex-row gap-6">
                            <Card text="PERSONALIZED FEEDBACK" link="/feedback/batting" />
                            <Card text="BATTERS AROUND THE WORLD" link="/community/batting" />
                        </div>
                    </div>
                    <div className="w-full lg:w-1/2">
                        <img
                            src="/sports_page/cricket/land_1.svg"
                            alt="Batting"
                            className="rounded-xl w-full h-auto shadow-xl"
                        />
                    </div>
                </div>

                {/* Bowling Section - Image Left */}
                <div className="flex flex-col lg:flex-row items-center justify-between gap-8 px-6 lg:px-20">
                    <div className="w-full lg:w-1/2">
                        <img
                            src="/sports_page/cricket/land_2.svg"
                            alt="Bowling"
                            className="rounded-xl w-full h-auto shadow-xl"
                        />
                    </div>
                    <div className="flex flex-col gap-6 w-full lg:w-1/2">
                        <UploadCard text="UPLOAD YOUR BOWLING VIDEOS" />
                        <div className="flex flex-col md:flex-row gap-6">
                            <Card text="PERSONALIZED FEEDBACK" link="/feedback/bowling" />
                            <Card text="BOWLERS AROUND THE WORLD" link="/community/bowling" />
                        </div>
                    </div>
                </div>

                {/* Fielding Section - Image Right */}
                <div className="flex flex-col-reverse lg:flex-row items-center justify-between gap-8 px-6 lg:px-20">
                    <div className="flex flex-col gap-6 w-full lg:w-1/2">
                        <UploadCard text="UPLOAD YOUR FIELDING VIDEOS" />
                        <div className="flex flex-col md:flex-row gap-6">
                            <Card text="PERSONALIZED FEEDBACK" link="/feedback/fielding" />
                            <Card text="FIELDERS AROUND THE WORLD" link="/community/fielding" />
                        </div>
                    </div>
                    <div className="w-full lg:w-1/2">
                        <img
                            src="/sports_page/cricket/land_3.svg"
                            alt="Fielding"
                            className="rounded-xl w-full h-auto shadow-xl"
                        />
                    </div>
                </div>

                {/* Wicket Keeping Section - Image Left */}
                <div className="flex flex-col lg:flex-row items-center justify-between gap-8 px-6 lg:px-20">
                    <div className="w-full lg:w-1/2">
                        <img
                            src="/sports_page/cricket_page_keeping.png"
                            alt="Wicket Keeping"
                            className="rounded-xl w-full h-auto shadow-xl"
                        />
                    </div>
                    <div className="flex flex-col gap-6 w-full lg:w-1/2">
                        <UploadCard text="UPLOAD YOUR WICKET KEEPING VIDEOS" />
                        <div className="flex flex-col md:flex-row gap-6">
                            <Card text="PERSONALIZED FEEDBACK" link="/feedback/wicketkeeper" />
                            <Card text="KEEPERS AROUND THE WORLD" link="/community/wicketkeeper" />
                        </div>
                    </div>
                </div>

            </div>
        </div>
    );
}
