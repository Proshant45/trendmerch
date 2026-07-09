"use client";

import React, { useState, useEffect } from "react";

export default function CountdownTimer() {
  const [mounted, setMounted] = useState(false);
  const [timeLeft, setTimeLeft] = useState({
    days: 0,
    hours: 0,
    minutes: 0,
    seconds: 0,
  });

  useEffect(() => {
    setTimeout(() => {
      setMounted(true);
    }, 0);

    // Set target date: 4 days from now
    const targetDate = new Date();
    targetDate.setDate(targetDate.getDate() + 4);
    targetDate.setHours(23, 59, 59, 0);

    const calculateTimeLeft = () => {
      const difference = +targetDate - +new Date();
      let newTimeLeft = { days: 0, hours: 0, minutes: 0, seconds: 0 };

      if (difference > 0) {
        newTimeLeft = {
          days: Math.floor(difference / (1000 * 60 * 60 * 24)),
          hours: Math.floor((difference / (1000 * 60 * 60)) % 24),
          minutes: Math.floor((difference / 1000 / 60) % 60),
          seconds: Math.floor((difference / 1000) % 60),
        };
      }
      setTimeLeft(newTimeLeft);
    };

    calculateTimeLeft();
    const timer = setInterval(calculateTimeLeft, 1000);

    return () => clearInterval(timer);
  }, []);

  if (!mounted) {
    return (
      <div className="flex space-x-2 text-zinc-400 font-mono animate-pulse">
        <span>03D</span> : <span>23H</span> : <span>59M</span> : <span>59S</span>
      </div>
    );
  }

  const formatNumber = (num: number) => String(num).padStart(2, "0");

  return (
    <div className="flex space-x-3 sm:space-x-4">
      {/* Days */}
      <div className="flex flex-col items-center">
        <div className="flex h-14 w-14 sm:h-16 sm:w-16 items-center justify-center rounded-lg border border-white/10 bg-zinc-950 font-mono text-xl sm:text-2xl font-black text-white shadow-[0_0_15px_rgba(138,255,0,0.1)]">
          {formatNumber(timeLeft.days)}
        </div>
        <span className="mt-1 text-[10px] font-bold tracking-widest text-zinc-500 uppercase">
          Days
        </span>
      </div>

      <div className="flex items-center justify-center h-14 sm:h-16 text-zinc-600 font-mono text-xl sm:text-2xl font-bold pb-1 sm:pb-1.5">:</div>

      {/* Hours */}
      <div className="flex flex-col items-center">
        <div className="flex h-14 w-14 sm:h-16 sm:w-16 items-center justify-center rounded-lg border border-white/10 bg-zinc-950 font-mono text-xl sm:text-2xl font-black text-white shadow-[0_0_15px_rgba(138,255,0,0.1)]">
          {formatNumber(timeLeft.hours)}
        </div>
        <span className="mt-1 text-[10px] font-bold tracking-widest text-zinc-500 uppercase">
          Hrs
        </span>
      </div>

      <div className="flex items-center justify-center h-14 sm:h-16 text-zinc-600 font-mono text-xl sm:text-2xl font-bold pb-1 sm:pb-1.5">:</div>

      {/* Minutes */}
      <div className="flex flex-col items-center">
        <div className="flex h-14 w-14 sm:h-16 sm:w-16 items-center justify-center rounded-lg border border-white/10 bg-zinc-950 font-mono text-xl sm:text-2xl font-black text-white shadow-[0_0_15px_rgba(138,255,0,0.1)]">
          {formatNumber(timeLeft.minutes)}
        </div>
        <span className="mt-1 text-[10px] font-bold tracking-widest text-zinc-500 uppercase">
          Min
        </span>
      </div>

      <div className="flex items-center justify-center h-14 sm:h-16 text-zinc-600 font-mono text-xl sm:text-2xl font-bold pb-1 sm:pb-1.5">:</div>

      {/* Seconds */}
      <div className="flex flex-col items-center">
        <div className="flex h-14 w-14 sm:h-16 sm:w-16 items-center justify-center rounded-lg border border-[#8aff00]/20 bg-zinc-950 font-mono text-xl sm:text-2xl font-black text-[#8aff00] shadow-[0_0_15px_rgba(138,255,0,0.15)] border-t-[#8aff00]">
          {formatNumber(timeLeft.seconds)}
        </div>
        <span className="mt-1 text-[10px] font-bold tracking-widest text-[#8aff00]/70 uppercase">
          Sec
        </span>
      </div>
    </div>
  );
}
